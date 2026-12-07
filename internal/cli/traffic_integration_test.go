package cli

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os/exec"
	"testing"
	"time"

	"tdev/internal/config"
	"tdev/internal/daemon"
	"tdev/internal/reconnect"
	"tdev/internal/sshx"
	"tdev/internal/testssh"
)

// Hold the response until EOF to verify half-close and distinguish the two
// directions in separate watch samples, without relying on transfer duration.
func TestTrafficWatchHalfClose(t *testing.T) {
	ssh := testssh.Start(t)
	root := t.TempDir()
	binary := buildCLI(t, Version)
	executeBinary(t, binary, root, ssh.Config, "", 0, "daemon", "start")
	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer listener.Close()
	payload := bytes.Repeat([]byte("test transfer\n"), 81920)
	go func() {
		conn, err := listener.Accept()
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetDeadline(time.Now().Add(20 * time.Second))
		b, err := io.ReadAll(conn)
		if err == nil {
			conn.Write(b)
		}
	}()
	addr, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := addr.Addr().(*net.TCPAddr).Port
	addr.Close()
	f, err := config.ParseForward("L", fmt.Sprintf("%d:%s", port, listener.Addr()))
	if err != nil {
		t.Fatal(err)
	}
	client, err := daemon.New(root)
	if err != nil {
		t.Fatal(err)
	}
	opts := sshx.Defaults()
	opts.ConfigFile = ssh.Config
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	_, err = client.Call(ctx, daemon.Request{Op: "forward", Server: "dev", Alias: ssh.Alias, SSH: opts, Forwards: []config.Forward{f}, Policy: reconnect.Defaults().Forward})
	if err != nil {
		t.Fatal(err)
	}
	watch := exec.CommandContext(ctx, binary, "--config-dir", root, "--json", "traffic", "--watch")
	out, err := watch.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = watch.Start(); err != nil {
		t.Fatal(err)
	}
	defer func() { cancel(); watch.Wait() }()
	decoder := json.NewDecoder(out)
	sample := func() trafficRate {
		t.Helper()
		var frame struct {
			OK   bool
			Data []trafficRate
		}
		if err := decoder.Decode(&frame); err != nil {
			t.Fatal(err)
		}
		if !frame.OK || len(frame.Data) != 1 {
			t.Fatalf("unexpected watch reply: %+v", frame)
		}
		return frame.Data[0]
	}
	idle := sample()
	if idle.UploadRate == nil || *idle.UploadRate != 0 || idle.DownloadRate == nil || *idle.DownloadRate != 0 {
		t.Fatalf("invalid idle sample: %+v", idle)
	}
	conn, err := net.DialTimeout("tcp4", fmt.Sprintf("127.0.0.1:%d", port), time.Second)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(15 * time.Second))
	if _, err = conn.Write(payload); err != nil {
		t.Fatal(err)
	}
	var up, down trafficRate
	for up.Upload < uint64(len(payload)) {
		up = sample()
	}
	if up.UploadRate == nil || *up.UploadRate <= 0 || up.Download != 0 {
		t.Fatalf("unexpected upload sample: %+v", up)
	}
	if err := conn.(*net.TCPConn).CloseWrite(); err != nil {
		t.Fatal(err)
	}
	received, err := io.ReadAll(conn)
	if err != nil || sha256.Sum256(received) != sha256.Sum256(payload) {
		t.Fatalf("incomplete response after half-close: %v", err)
	}
	for down.Download < uint64(len(payload)) {
		down = sample()
	}
	if down.DownloadRate == nil || *down.DownloadRate <= 0 || down.Upload != uint64(len(payload)) || down.Download != down.Upload {
		t.Fatalf("unexpected download sample: %+v", down)
	}
	t.Logf("watch upload %.0f B/s, download %.0f B/s; %d bytes each way", *up.UploadRate, *down.DownloadRate, down.Download)
}
