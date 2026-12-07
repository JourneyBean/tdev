package forward

import (
	"context"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"sync"
	"sync/atomic"

	"tdev/internal/config"
	"tdev/internal/traffic"
)

type relay struct {
	spec      string
	listeners []net.Listener
	close     func()
}

func newRelay(ctx context.Context, parent string, f config.Forward, count *traffic.Counter) (*relay, error) {
	// A private Unix socket joins the relay to the OpenSSH master. No
	// additional TCP port is exposed, even temporarily.
	dir, err := os.MkdirTemp(parent, "r-")
	if err != nil {
		return nil, err
	}
	path := filepath.Join(dir, "s")
	ctx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	r := &relay{}
	r.close = func() {
		cancel()
		for _, l := range r.listeners {
			l.Close()
		}
		wg.Wait()
		os.RemoveAll(dir)
	}
	target := net.JoinHostPort(f.TargetHost, strconv.Itoa(f.TargetPort))
	bind := net.JoinHostPort(f.BindAddress, strconv.Itoa(f.ListenPort))
	network, address := "tcp", target
	up, down := &count.Download, &count.Upload
	if f.Direction == "R" {
		r.spec = bind + ":" + path
		var l net.Listener
		l, err = net.Listen("unix", path)
		if err == nil {
			r.listeners = append(r.listeners, l)
		}
	} else {
		r.spec = path + ":" + target
		network, address = "unix", path
		up, down = &count.Upload, &count.Download
		r.listeners, err = relayListeners(ctx, f.BindAddress, strconv.Itoa(f.ListenPort))
	}
	if err != nil {
		r.close()
		return nil, err
	}
	for _, l := range r.listeners {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				conn, err := l.Accept()
				if err != nil {
					return
				}
				wg.Add(1)
				go func() {
					defer wg.Done()
					relayConnection(ctx, conn, network, address, up, down)
				}()
			}
		}()
	}
	return r, nil
}

func relayConnection(ctx context.Context, conn net.Conn, network, address string, up, down *atomic.Uint64) {
	defer conn.Close()
	dst, err := (&net.Dialer{}).DialContext(ctx, network, address)
	if err != nil {
		return
	}
	defer dst.Close()
	stop := context.AfterFunc(ctx, func() { conn.Close(); dst.Close() })
	defer stop()
	done := make(chan struct{})
	go func() { copyCounted(dst, conn, up); close(done) }()
	copyCounted(conn, dst, down)
	<-done
}

func relayListeners(ctx context.Context, host, port string) ([]net.Listener, error) {
	if host == "*" {
		l, err := net.Listen("tcp", net.JoinHostPort("", port))
		if err != nil {
			return nil, err
		}
		return []net.Listener{l}, nil
	}
	var ips []net.IPAddr
	var err error
	if host == "localhost" {
		ips = []net.IPAddr{{IP: net.IPv4(127, 0, 0, 1)}, {IP: net.IPv6loopback}}
	} else {
		ips, err = net.DefaultResolver.LookupIPAddr(ctx, host)
		if err != nil {
			return nil, err
		}
	}
	var listeners []net.Listener
	for _, ip := range ips {
		network := "tcp6"
		if ip.IP.To4() != nil {
			network = "tcp4"
		}
		var l net.Listener
		l, err = net.Listen(network, net.JoinHostPort(ip.String(), port))
		if err == nil {
			listeners = append(listeners, l)
		}
	}
	if len(listeners) == 0 {
		return nil, err
	}
	return listeners, nil
}

type countedWriter struct {
	dst   io.Writer
	count *atomic.Uint64
}

func (w countedWriter) Write(p []byte) (int, error) {
	n, err := w.dst.Write(p)
	w.count.Add(uint64(n))
	return n, err
}
func copyCounted(dst, src net.Conn, count *atomic.Uint64) {
	_, err := io.Copy(countedWriter{dst, count}, src)
	if err != nil {
		src.Close()
		dst.Close()
		return
	}
	if c, ok := dst.(interface{ CloseWrite() error }); ok {
		c.CloseWrite()
	}
}
