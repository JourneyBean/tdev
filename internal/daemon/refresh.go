package daemon

import "tdev/internal/protocol"

type RefreshResult struct {
	Forwards int `json:"forwards"`
	Web      int `json:"web"`
}

func (s *supervisor) refresh() (State, error) {
	forwards, err := s.refreshForwards()
	if err != nil {
		return State{}, err
	}
	result := RefreshResult{Forwards: forwards, Web: s.web.Refresh()}
	return State{Protocol: Protocol, Refresh: &result}, nil
}

func (s *supervisor) refreshForwards() (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.ctx.Err() != nil || s.stopping {
		return 0, protocol.Fail("DAEMON_UNAVAILABLE", 6, "daemon is stopping")
	}
	count := 0
	for key, entry := range s.forwards {
		if entry.finished && entry.state.State == "failed" {
			s.forwards[key] = s.newForward(entry.request, entry.definition, entry)
			count++
		}
	}
	return count, nil
}
