package cli

import (
	"context"
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"
	"tdev/internal/daemon"
	"tdev/internal/protocol"
	"tdev/internal/traffic"
)

type trafficRate struct {
	traffic.Sample
	UploadRate   *float64 `json:"upload_bytes_per_second"`
	DownloadRate *float64 `json:"download_bytes_per_second"`
}

func rates(before, after []traffic.Sample, elapsed time.Duration) []trafficRate {
	old := map[string]traffic.Sample{}
	for _, r := range before {
		old[r.ID] = r
	}
	rows := make([]trafficRate, 0, len(after))
	for _, r := range after {
		row := trafficRate{Sample: r}
		if prev, ok := old[r.ID]; ok && elapsed > 0 && r.Upload >= prev.Upload && r.Download >= prev.Download {
			up := float64(r.Upload-prev.Upload) / elapsed.Seconds()
			down := float64(r.Download-prev.Download) / elapsed.Seconds()
			row.UploadRate, row.DownloadRate = &up, &down
		}
		rows = append(rows, row)
	}
	return rows
}

func formatRate(rate *float64) string {
	if rate == nil {
		return "—"
	}
	n := *rate
	for _, unit := range []string{"B/s", "KiB/s", "MiB/s", "GiB/s"} {
		if n < 1024 || unit == "GiB/s" {
			return fmt.Sprintf("%.1f %s", n, unit)
		}
		n /= 1024
	}
	return ""
}
func (a *app) trafficCommand() {
	var watch bool
	cmd := &cobra.Command{Use: "traffic", Short: "Show transfer rates for daemon-managed SSH tunnels", Args: cobra.NoArgs, RunE: func(c *cobra.Command, _ []string) error {
		client, err := daemon.New(a.store.Root)
		if err != nil {
			return err
		}
		snapshot := func() ([]traffic.Sample, time.Time, error) {
			ctx, cancel := context.WithTimeout(c.Context(), a.timeout)
			defer cancel()
			state, err := client.Call(ctx, daemon.Request{Op: "traffic"})
			if err != nil && protocol.Normalize(err).Code == "INVALID_CONFIG" {
				return nil, time.Time{}, protocol.Fail("PROTOCOL_INCOMPATIBLE", 8, "traffic requires the current daemon; run tdev daemon restart")
			}
			return state.Traffic, time.Now(), err
		}
		before, start, err := snapshot()
		if err != nil {
			return err
		}
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-c.Context().Done():
				return c.Context().Err()
			case <-ticker.C:
			}
			after, end, err := snapshot()
			if err != nil {
				return err
			}
			rows := rates(before, after, end.Sub(start))
			if a.json {
				err = protocol.Write(a.out, rows, nil)
			} else {
				if f, ok := a.out.(*os.File); watch && ok && term.IsTerminal(int(f.Fd())) {
					fmt.Fprint(a.out, "\x1b[H\x1b[2J")
				}
				w := tabwriter.NewWriter(a.out, 0, 4, 2, ' ', 0)
				fmt.Fprintln(w, "SERVER\tPROJECT/NAME\tTUNNEL\tSTATE\t↑ UPLOAD\t↓ DOWNLOAD")
				for _, r := range rows {
					fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", r.Server, r.Project, r.Tunnel, r.State, formatRate(r.UploadRate), formatRate(r.DownloadRate))
				}
				if len(rows) == 0 {
					fmt.Fprintln(w, "No daemon-managed SSH tunnels.")
				}
				err = w.Flush()
			}
			if err != nil || !watch {
				return err
			}
			before, start = after, end
		}
	}}
	cmd.Flags().BoolVar(&watch, "watch", false, "refresh every second until interrupted")
	a.root.AddCommand(cmd)
}
