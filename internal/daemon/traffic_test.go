package daemon

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"tdev/internal/config"
	"tdev/internal/reconnect"
	"tdev/internal/sshx"
	"tdev/internal/testssh"
	"tdev/internal/traffic"
)

func TestTunnelFileTraffic(t *testing.T) {
	ssh := testssh.Start(t)
	c, err := New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { os.RemoveAll(c.Dir) })
	serveTest(t, c)
	path := filepath.Join(t.TempDir(), "file")
	data := bytes.Repeat([]byte("0123456789abcdef"), 65536)
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "PUT" {
			f, err := os.Create(path)
			if err != nil {
				t.Error(err)
				w.WriteHeader(500)
				return
			}
			_, err = io.Copy(f, r.Body)
			closeErr := f.Close()
			if err != nil || closeErr != nil {
				t.Errorf("write upload: %v %v", err, closeErr)
				w.WriteHeader(500)
			}
			return
		}
		http.ServeFile(w, r, path)
	}))
	defer upstream.Close()
	port := upstream.Listener.Addr().(*net.TCPAddr).Port
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	opts := sshx.Defaults()
	opts.ConfigFile = ssh.Config
	req := Request{Alias: ssh.Alias, SSH: opts, Server: "dev", SharedSSH: true, Policy: reconnect.Defaults().Forward}
	snapshot := func(t *testing.T, tunnel string) traffic.Sample {
		t.Helper()
		state, err := c.Call(ctx, Request{Op: "traffic"})
		if err != nil {
			t.Fatal(err)
		}
		for _, row := range state.Traffic {
			if row.Tunnel == tunnel {
				return row
			}
		}
		t.Fatalf("missing tunnel %s", tunnel)
		return traffic.Sample{}
	}
	client := http.Client{Timeout: 10 * time.Second}
	for _, kind := range []string{"L", "R", "web"} {
		t.Run(kind, func(t *testing.T) {
			p := freePort(t)
			r := req
			tunnel := "web/files"
			if kind == "web" {
				r.Op = "web"
				r.Name = "demo"
				r.WebPort = p
				r.WebHTTPSPort = freePort(t)
				r.HTTP = []config.HTTPService{{Name: "files", Hostname: "files.localhost", TargetHost: "127.0.0.1", TargetPort: port}}
			} else {
				r.Op = "forward"
				f, _ := config.ParseForward(kind, fmt.Sprintf("%d:127.0.0.1:%d", p, port))
				r.Forwards = []config.Forward{f}
				tunnel = "-" + kind + " " + f.Spec()
			}
			if _, err := c.Call(ctx, r); err != nil {
				t.Fatal(err)
			}
			wait(t, func() bool { return snapshot(t, tunnel).State == "ready" })
			before := snapshot(t, tunnel)
			request := func(method string, body io.Reader) []byte {
				req, err := http.NewRequestWithContext(ctx, method, "http://127.0.0.1:"+strconv.Itoa(p)+"/file", body)
				if err != nil {
					t.Fatal(err)
				}
				req.Host = "files.localhost"
				res, err := client.Do(req)
				if err != nil {
					t.Fatal(err)
				}
				defer res.Body.Close()
				b, err := io.ReadAll(res.Body)
				if err != nil || res.StatusCode != 200 {
					t.Fatalf("%s: %d %v", method, res.StatusCode, err)
				}
				return b
			}
			request("PUT", bytes.NewReader(data))
			middle := snapshot(t, tunnel)
			got := request("GET", nil)
			if sha256.Sum256(got) != sha256.Sum256(data) {
				t.Fatal("download differs from upload")
			}
			end := snapshot(t, tunnel)
			sent, received := middle.Upload-before.Upload, end.Download-middle.Download
			putReply, getRequest := middle.Download-before.Download, end.Upload-middle.Upload
			if kind == "R" {
				sent, received, putReply, getRequest = putReply, getRequest, sent, received
			}
			if sent < uint64(len(data)) || received < uint64(len(data)) || putReply > 4096 || getRequest > 4096 {
				t.Fatalf("PUT/GET direction or counts: %+v %+v %+v", before, middle, end)
			}
			t.Logf("PUT up/down %d/%d B, GET up/down %d/%d B, SHA-256 matches", middle.Upload-before.Upload, middle.Download-before.Download, end.Upload-middle.Upload, end.Download-middle.Download)
		})
	}
}
