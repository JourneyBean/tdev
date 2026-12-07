package daemon

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"tdev/internal/config"
	"tdev/internal/forward"
	"tdev/internal/protocol"
	"tdev/internal/reconnect"
	"tdev/internal/sshx"
	"tdev/internal/traffic"
	"tdev/internal/transfer"
	"tdev/internal/webproxy"
)

type connection struct {
	mu              sync.Mutex
	request         Request
	transport       Transport
	changed         chan struct{}
	err             error
	foregroundUntil time.Time
}

type managedForward struct {
	count      *traffic.Counter
	resources  map[string][]ResourceRef
	request    Request
	definition config.Forward
	group      *forward.Group
	state      ForwardState
	ready      chan struct{}
	finished   bool
	owners     map[string]bool
	durable    bool
}

type supervisor struct {
	webDiscovery       func(context.Context, Request) (any, error)
	web                *webproxy.Manager
	webMu              sync.Mutex
	webStopped         map[string]bool
	webAutostartErrors map[string]string
	binarySHA256       string
	client             Client
	ctx                context.Context
	stop               context.CancelFunc
	mu                 sync.Mutex
	connections        map[string]*connection
	forwards           map[string]*managedForward
	wg                 sync.WaitGroup
	desired            map[string]Request
	service            func(context.Context, Request) (any, error)
	stopping           bool
	leases             map[string]*lease
	mounts             map[string]*managedMount
	mountMu            sync.Mutex
	forwardMu          sync.Mutex
	warnings           []string
	ephemeralMounts    map[string]bool
	channels           map[string]Allocation
}

func identity(r Request) string {
	b, _ := json.Marshal([]any{r.Local, r.Alias, r.SSH})
	hash := sha256.Sum256(b)
	return fmt.Sprintf("%x", hash)
}

// Serve owns the lifetime lock, Unix socket and all control/forward transports.
func (c Client) Serve(ctx context.Context, services ...func(context.Context, Request) (any, error)) error {
	lockCtx, cancelLock := context.WithTimeout(ctx, time.Second)
	unlock, err := (config.Store{Root: c.Dir}).Lock(lockCtx, "daemon", "serve")
	cancelLock()
	if err != nil {
		return err
	}
	defer unlock()
	// Recover after abrupt daemon death: these sockets are in our private tree.
	// Remote tmux sessions survive closing their old transports.
	if err = c.closeTransports(); err != nil {
		return err
	}
	// Only the lifetime-lock owner may remove a stale socket.
	if err = os.Remove(c.Socket()); err != nil && !os.IsNotExist(err) {
		return err
	}
	listener, err := net.Listen("unix", c.Socket())
	if err != nil {
		return err
	}
	defer os.Remove(c.Socket())
	if err = os.Chmod(c.Socket(), 0600); err != nil {
		listener.Close()
		return err
	}
	ctx, cancel := context.WithCancel(ctx)
	defer cancel()
	s := &supervisor{client: c, ctx: ctx, stop: cancel, connections: map[string]*connection{}, forwards: map[string]*managedForward{}, desired: map[string]Request{}}
	if executable, e := os.Executable(); e == nil {
		s.binarySHA256, _ = transfer.Hash(executable)
	}
	s.web = webproxy.New()
	s.webStopped = map[string]bool{}
	s.webAutostartErrors = map[string]string{}
	defer s.web.Stop("", "")
	s.leases = map[string]*lease{}
	s.mounts = map[string]*managedMount{}
	s.channels = map[string]Allocation{}
	if err = s.loadMountOwnership(); err != nil {
		listener.Close()
		return err
	}
	if len(services) > 0 {
		s.service = services[0]
	}
	if len(services) > 1 {
		s.webDiscovery = services[1]
	}
	if err = s.restore(); err != nil {
		listener.Close()
		return err
	}
	s.startWebAutostart()
	server := &http.Server{Handler: s, ReadHeaderTimeout: 2 * time.Second, ReadTimeout: 5 * time.Second}
	closed := make(chan struct{})
	go func() { <-ctx.Done(); _ = server.Close(); close(closed) }()
	err = server.Serve(listener)
	cancel()
	<-closed
	// Closing the HTTP server doesn't wait for handlers. The mutex prevents new
	// resource registrations after cancellation; watchers own final cleanup.
	s.mu.Lock()
	s.mu.Unlock()
	s.wg.Wait()
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}

func (s *supervisor) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	var req Request
	var state State
	var err error
	if r.Method != "POST" || r.URL.Path != "/control" {
		http.NotFound(w, r)
		return
	}
	if err = json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&req); err == nil {
		switch req.Op {
		case "status":
			state = s.status()
		case "refresh":
			state, err = s.refresh()
		case "traffic":
			state = State{Protocol: Protocol, Traffic: s.traffic()}
		case "inspect":
			inspection := s.inspect(r.Context())
			state = State{Protocol: Protocol, PID: os.Getpid(), Inspection: &inspection}
		case "channel":
			s.holdChannel(w, r, req.Allocation)
			return
		case "stop":
			state = s.status()
			s.mu.Lock()
			s.stopping = true
			s.mu.Unlock()
			if !req.Preserve {
				s.mu.Lock()
				s.desired = map[string]Request{}
				err = s.save()
				s.mu.Unlock()
			}
			// Return the acknowledgement before closing client connections.
			defer s.stop()
		case "acquire", "adopt":
			state, err = s.acquire(req)
		case "lookup":
			state, err = s.lookup(req)
		case "web":
			state, err = s.startWeb(req, false)
		case "web-stop":
			state, err = s.stopWeb(req)
		case "forward":
			state, err = s.startForwards(r.Context(), req)
		case "forward-stop":
			err = s.stopTemporaryForwards(req)
			state = s.status()
		case "lease-start":
			err = s.beginLease(req.Owner)
			state = State{Protocol: Protocol}
		case "lease":
			err = s.holdLease(r.Context(), req.Owner)
			state = State{Protocol: Protocol}
		case "release":
			s.releaseLease(req.Owner)
			state = State{Protocol: Protocol}
		case "mount":
			if s.service == nil {
				err = config.Invalid("daemon service unavailable")
			} else {
				s.mu.Lock()
				if s.ctx.Err() != nil || s.stopping {
					s.mu.Unlock()
					err = config.Invalid("daemon is stopping")
					break
				}
				s.wg.Add(1)
				s.mu.Unlock()
				defer s.wg.Done()
				state, err = s.startMount(r.Context(), req)
			}
		default:
			err = config.Invalid("unknown daemon operation")
		}
	}
	response := reply{State: state}
	if err != nil {
		response.Error = protocol.Normalize(err)
		response.Exit = response.Error.Exit
	}
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(response)
	if f, ok := w.(http.Flusher); ok {
		f.Flush()
	}
}

func (s *supervisor) status() State {
	s.mu.Lock()
	state := State{Protocol: Protocol, PID: os.Getpid(), Connections: len(s.connections), Forwards: []ForwardState{}}
	state.BinarySHA256 = s.binarySHA256
	state.TemporaryForwards = true
	state.WebSupported = true
	state.WebTLSSupported = true
	state.WebSeparatePorts = true
	state.Warnings = append(append([]string(nil), s.warnings...), s.webAutostartWarnings()...)
	for _, m := range s.mounts {
		state.Mounts = append(state.Mounts, MountState{Resources: m.request.Resources, Path: m.path, PID: m.pid})
	}
	sort.Slice(state.Mounts, func(i, j int) bool { return state.Mounts[i].Path < state.Mounts[j].Path })
	for _, f := range s.forwards {
		snapshot := f.state
		snapshot.Resources = f.resourceRefs()
		state.Forwards = append(state.Forwards, snapshot)
	}
	s.mu.Unlock()
	// Stopping a Web route can wait for a worker acquiring the SSH master.
	// Read Web state without holding the connection registry lock.
	if s.web != nil {
		state.Web = s.web.States()
	}
	sort.Slice(state.Forwards, func(i, j int) bool { return state.Forwards[i].Spec < state.Forwards[j].Spec })
	return state
}

func (s *supervisor) acquire(req Request) (State, error) {
	socket, _, err := s.acquireTransport(s.ctx, req, false)
	if err != nil {
		return State{}, err
	}
	return State{Protocol: Protocol, Socket: socket}, nil
}

// Shared forwarding workers wait for interactive authentication through the
// same connection entry. The signal changes when its master is lost or replaced.
func (s *supervisor) sharedTransport(req Request) forward.Acquire {
	return func(ctx context.Context) (string, <-chan struct{}, error) {
		return s.acquireTransport(ctx, Request{Op: "acquire", Alias: req.Alias, SSH: req.SSH}, true)
	}
}

func (s *supervisor) acquireTransport(ctx context.Context, req Request, waitForLogin bool) (string, <-chan struct{}, error) {
	if err := sshRequest(req); err != nil {
		return "", nil, err
	}
	if req.Op == "adopt" {
		// Interactive authentication happens in the calling terminal. Only sockets
		// created in this daemon's private runtime tree may be handed to it.
		if filepath.Dir(filepath.Dir(req.Socket)) != s.client.Dir || !strings.HasPrefix(filepath.Base(filepath.Dir(req.Socket)), "ssh-") || filepath.Base(req.Socket) != "m" {
			return "", nil, config.Invalid("invalid daemon transport socket")
		}
	}
	key := identity(req)
	s.mu.Lock()
	if s.ctx.Err() != nil || s.stopping {
		s.mu.Unlock()
		return "", nil, protocol.Fail("DAEMON_UNAVAILABLE", 6, "daemon is stopping")
	}
	e := s.connections[key]
	if e == nil {
		persisted := req
		persisted.Op, persisted.Socket = "acquire", ""
		s.desired[key] = persisted
		if err := s.save(); err != nil {
			s.mu.Unlock()
			return "", nil, err
		}
		e = &connection{request: req, changed: make(chan struct{})}
		s.connections[key] = e
		s.wg.Add(1)
		go s.watch(e)
	}
	s.mu.Unlock()
	e.mu.Lock()
	defer e.mu.Unlock()
	if s.ctx.Err() != nil {
		return "", nil, s.ctx.Err()
	}
	if req.Op == "adopt" {
		candidate := Transport{Socket: req.Socket}
		if err := candidate.Control(s.ctx, "check"); err != nil {
			return "", nil, err
		}
		// A background acquisition may have completed while the user was
		// authenticating. Preserve its channels and listeners if it is live.
		if e.transport.Socket != candidate.Socket {
			if e.transport.Socket != "" && e.transport.Control(s.ctx, "check") == nil {
				candidate.Close()
			} else {
				e.replaceTransport(candidate)
			}
		}
		e.err = nil
		e.foregroundUntil = time.Time{}
	}
	if waitForLogin && e.err != nil && protocol.Normalize(e.err).Code == sshx.AuthRequired {
		return "", e.changed, e.err
	}
	if err := s.ensure(ctx, e); err != nil {
		return "", e.changed, err
	}
	return e.transport.Socket, e.changed, nil
}

func (s *supervisor) lookup(req Request) (State, error) {
	if err := sshRequest(req); err != nil {
		return State{}, err
	}
	s.mu.Lock()
	e := s.connections[identity(req)]
	stopping := s.stopping || s.ctx.Err() != nil
	s.mu.Unlock()
	if stopping {
		return State{}, protocol.Fail("DAEMON_UNAVAILABLE", 6, "daemon is stopping")
	}
	state := State{Protocol: Protocol}
	if e == nil {
		return state, nil
	}
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.transport.Socket != "" {
		ctx, cancel := context.WithTimeout(s.ctx, time.Second)
		defer cancel()
		if e.transport.Control(ctx, "check") == nil {
			state.Socket = e.transport.Socket
			return state, nil
		}
	}
	e.foregroundUntil = time.Now().Add(req.SSH.ConnectTimeout + 5*time.Second)
	return state, nil
}

func sshRequest(req Request) error {
	if err := sshx.CheckAlias(req.Alias); err != nil {
		return config.Invalid("invalid SSH alias")
	}
	return req.SSH.Validate()
}

func (e *connection) replaceTransport(next Transport) {
	if e.transport.Socket != "" {
		e.transport.Close()
	}
	e.transport = next
	close(e.changed)
	e.changed = make(chan struct{})
}

func (s *supervisor) ensure(parent context.Context, e *connection) error {
	if err := parent.Err(); err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(parent, e.request.SSH.ConnectTimeout+5*time.Second)
	defer cancel()
	if e.transport.Socket != "" {
		if err := e.transport.Control(ctx, "check"); err == nil {
			return nil
		}
		if err := parent.Err(); err != nil {
			return err
		}
		e.replaceTransport(Transport{})
	}
	next, err := StartTransport(ctx, s.client.Dir, e.request.Alias, e.request.SSH, true)
	if err != nil && parent.Err() != nil {
		return parent.Err()
	}
	e.err = err
	if err == nil {
		e.replaceTransport(next)
	}
	return e.err
}

func (s *supervisor) watch(e *connection) {
	defer s.wg.Done()
	defer func() {
		e.mu.Lock()
		defer e.mu.Unlock()
		if e.transport.Socket != "" {
			e.transport.Close()
		}
	}()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			e.mu.Lock()
			if time.Now().After(e.foregroundUntil) && (e.err == nil || reconnect.Retryable(e.err)) {
				_ = s.ensure(s.ctx, e)
			}
			e.mu.Unlock()
		}
	}
}

func (s *supervisor) startForwards(ctx context.Context, req Request) (State, error) {
	return s.runForwards(ctx, req, true)
}

func (s *supervisor) runForwards(ctx context.Context, req Request, rollback bool) (result State, resultErr error) {
	// Roll back a temporary group if any listener fails, including cancelled startup.
	defer func() {
		if rollback && resultErr != nil && strings.HasPrefix(req.Name, "forward-") && config.ValidName(req.Name) && config.ValidName(req.Server) {
			_ = s.stopTemporaryForwards(req)
		}
	}()
	if req.Name != "" && (!strings.HasPrefix(req.Name, "forward-") || !config.ValidName(req.Name) || !config.ValidName(req.Server)) {
		return State{}, config.Invalid("invalid temporary forward identity")
	}
	for _, r := range req.Resources {
		if !config.ValidName(r.Server) || !config.ValidName(r.Name) || (r.Kind != "forward" && r.Kind != "temporary") || (r.Detail != "" && !config.ValidName(r.Detail)) {
			return State{}, config.Invalid("invalid forward resource reference")
		}
	}
	s.forwardMu.Lock()
	defer s.forwardMu.Unlock()
	if !req.Local {
		if err := sshRequest(req); err != nil {
			return State{}, err
		}
	}
	if err := req.Policy.Validate(); err != nil {
		return State{}, err
	}
	// Parse every specification using the product validator before opening listeners.
	for _, f := range req.Forwards {
		if err := f.Validate(); err != nil {
			return State{}, err
		}
	}
	var entries []*managedForward
	s.mu.Lock()
	if s.ctx.Err() != nil || s.stopping {
		s.mu.Unlock()
		return State{}, protocol.Fail("DAEMON_UNAVAILABLE", 6, "daemon is stopping")
	}
	if req.Owner != "" && s.leases[req.Owner] == nil {
		s.mu.Unlock()
		return State{}, config.Invalid("lease expired")
	}
	for _, f := range req.Forwards {
		key := identity(req) + "/" + f.Direction + "/" + f.Spec()
		if req.Name != "" {
			key += "/" + req.Server + "/" + req.Name
		}
		e := s.forwards[key]
		if e == nil || e.finished {
			e = s.newForward(req, f, e)
			s.forwards[key] = e
		}
		if e.resources == nil {
			e.resources = map[string][]ResourceRef{}
		}
		refs := []ResourceRef{}
		for _, r := range req.Resources {
			if len(req.Forwards) == 1 || r.Detail == f.ID || r.Kind == "temporary" {
				refs = append(refs, r)
			}
		}
		if req.Name != "" {
			refs = append(refs, ResourceRef{Server: req.Server, Name: req.Name, Kind: "temporary"})
		}
		e.resources[req.Owner] = uniqueResources(append(e.resources[req.Owner], refs...))
		if req.Owner == "" {
			e.durable = true
			persisted := req
			persisted.Forwards = []config.Forward{f}
			persisted.Resources = e.resources[""]
			s.desired[key] = persisted
			if err := s.save(); err != nil {
				s.mu.Unlock()
				return State{}, err
			}
		} else {
			e.owners[req.Owner] = true
		}
		entries = append(entries, e)
	}
	s.mu.Unlock()
	for _, e := range entries {
		select {
		case <-ctx.Done():
			return State{}, ctx.Err()
		case <-e.ready:
		}
		s.mu.Lock()
		state := e.state
		s.mu.Unlock()
		if state.State != "ready" {
			code := "CONNECTION_FAILED"
			if state.State == "unauthorized" {
				code = sshx.AuthRequired
			}
			return State{}, protocol.Fail(code, 6, "forward %s: %s %s", state.Spec, state.State, state.Error)
		}
	}
	return s.status(), nil
}

// newForward starts a single mapping. The caller holds s.mu.
func (s *supervisor) newForward(req Request, f config.Forward, previous *managedForward) *managedForward {
	opts := req.SSH
	opts.MasterDirectory = s.client.Dir
	var group *forward.Group
	var count *traffic.Counter
	if req.Local {
		group = forward.StartLocal(s.ctx, []config.Forward{f})
	} else {
		count = traffic.New()
		if previous != nil {
			count = previous.count
		}
		var acquire forward.Acquire
		if req.SharedSSH {
			acquire = s.sharedTransport(req)
		}
		group = forward.StartMetered(s.ctx, req.Alias, opts, f, req.Policy, acquire, count)
	}
	e := &managedForward{count: count,
		request: req, definition: f, group: group, ready: make(chan struct{}),
		state:  ForwardState{Name: req.Name, Server: req.Server, Spec: "-" + f.Direction + " " + f.Spec(), State: "connecting"},
		owners: map[string]bool{}, resources: map[string][]ResourceRef{},
	}
	if previous != nil {
		e.owners, e.resources, e.durable = previous.owners, previous.resources, previous.durable
	}
	s.wg.Add(1)
	go s.forwardEvents(e)
	return e
}

// save is called with the supervisor mutex held. Only connection preferences
// and forwarding definitions are persisted, with the same privacy as client.yaml.
func (s *supervisor) save() error {
	b, err := json.Marshal(s.desired)
	if err != nil {
		return err
	}
	return config.AtomicWrite(filepath.Join(s.client.Dir, "desired.json"), b, 0600)
}

func (s *supervisor) restore() error {
	b, err := os.ReadFile(filepath.Join(s.client.Dir, "desired.json"))
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	var requests map[string]Request
	if len(b) > 4<<20 {
		return config.Invalid("daemon state exceeds 4 MiB")
	}
	if err = json.Unmarshal(b, &requests); err != nil {
		return config.Invalid("invalid daemon state: %v", err)
	}
	s.desired = make(map[string]Request, len(requests))
	refreshed := false
	for key, req := range requests {
		// CLI-backed daemons re-read current project policy on every generation.
		// This also drops services manually opened with autostart:false.
		if req.Op == "web" && s.webDiscovery != nil {
			delete(requests, key)
			refreshed = true
			continue
		}
		s.desired[key] = req
	}
	if refreshed {
		if err := s.save(); err != nil {
			return err
		}
	}
	// Restoration is asynchronous so offline targets cannot delay local readiness.
	for _, req := range requests {
		req := req
		s.wg.Add(1)
		go func() {
			defer s.wg.Done()
			switch req.Op {
			case "acquire":
				_, _ = s.acquire(req)
			case "web":
				if _, err := s.startWeb(req, true); err != nil {
					s.mu.Lock()
					s.warnings = append(s.warnings, "web recovery: "+err.Error())
					s.mu.Unlock()
				}
			case "forward":
				_, _ = s.runForwards(s.ctx, req, false)
			}
		}()
	}
	return nil
}

func (s *supervisor) forwardEvents(e *managedForward) {
	defer s.wg.Done()
	defer e.group.Close()
	var ready sync.Once
	for event := range e.group.Events {
		if event.State == "failed" {
			// Each group owns one mapping. Release its listener before publishing
			// a terminal failure that can be retried by refresh.
			e.group.Close()
		}
		s.mu.Lock()
		e.state.State, e.state.Error = event.State, event.Error
		e.finished = event.State == "failed"
		s.mu.Unlock()
		if event.State != "connecting" {
			ready.Do(func() { close(e.ready) })
		}
	}
	s.mu.Lock()
	e.finished = true
	s.mu.Unlock()
	ready.Do(func() { close(e.ready) })
}

// stopTemporaryForwards removes only a named temporary group and its recovery registration.
func (s *supervisor) stopTemporaryForwards(req Request) error {
	if !strings.HasPrefix(req.Name, "forward-") || !config.ValidName(req.Name) || !config.ValidName(req.Server) {
		return config.Invalid("invalid temporary forward identity")
	}
	s.forwardMu.Lock()
	defer s.forwardMu.Unlock()
	s.mu.Lock()
	var groups []*forward.Group
	for key, e := range s.forwards {
		if e.request.Name == req.Name && e.request.Server == req.Server {
			delete(s.forwards, key)
			delete(s.desired, key)
			groups = append(groups, e.group)
		}
	}
	err := s.save()
	s.mu.Unlock()
	for _, g := range groups {
		g.Close()
	}
	return err
}
