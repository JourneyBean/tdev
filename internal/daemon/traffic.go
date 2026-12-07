package daemon

import (
	"sort"
	"strings"
	"tdev/internal/traffic"
)

func (s *supervisor) traffic() []traffic.Sample {
	rows := s.web.Traffic()
	s.mu.Lock()
	for _, f := range s.forwards {
		if f.count == nil {
			continue
		}
		server := f.request.Server
		var names []string
		for _, ref := range f.resourceRefs() {
			if server == "" {
				server = ref.Server
			}
			names = append(names, ref.Name)
		}
		if server == "" {
			server = f.request.Alias
		}
		project := strings.Join(names, ",")
		if project == "" {
			project = f.request.Name
		}
		rows = append(rows, f.count.Sample(server, project, f.state.Spec, f.state.State))
	}
	s.mu.Unlock()
	sort.Slice(rows, func(i, j int) bool {
		a, b := rows[i], rows[j]
		if a.Server != b.Server {
			return a.Server < b.Server
		}
		if a.Project != b.Project {
			return a.Project < b.Project
		}
		return a.Tunnel < b.Tunnel
	})
	return rows
}
