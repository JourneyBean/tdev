// Package traffic measures bytes crossing the local end of a tunnel.
package traffic

import (
	"sync/atomic"

	"tdev/internal/config"
)

type Counter struct {
	ID               string
	Upload, Download atomic.Uint64
}

func New() *Counter { return &Counter{ID: config.NewID()} }

type Sample struct {
	ID       string `json:"id"`
	Server   string `json:"server"`
	Project  string `json:"project,omitempty"`
	Tunnel   string `json:"tunnel"`
	State    string `json:"state"`
	Upload   uint64 `json:"upload_bytes"`
	Download uint64 `json:"download_bytes"`
}

func (c *Counter) Sample(server, project, tunnel, state string) Sample {
	return Sample{ID: c.ID, Server: server, Project: project, Tunnel: tunnel, State: state, Upload: c.Upload.Load(), Download: c.Download.Load()}
}
