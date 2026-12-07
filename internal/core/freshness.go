package core

import (
	"context"
	"strconv"
	"strings"
	"time"
)

// HostFreshness is one machine's generation age vs repo HEAD.
type HostFreshness struct {
	Host       string    `json:"host"`
	Commit     string    `json:"commit,omitempty"`
	Head       string    `json:"head,omitempty"`
	Behind     int       `json:"behind"`
	AgeSeconds int64     `json:"ageSeconds,omitempty"`
	DeployedAt time.Time `json:"deployedAt,omitzero"`
	State      string    `json:"state,omitempty"`
	Error      string    `json:"error,omitempty"`
}

// FleetFreshness is GET /api/fleet/freshness.
type FleetFreshness struct {
	Head  string          `json:"head"`
	Hosts []HostFreshness `json:"hosts"`
}

// FleetFreshness builds freshness from deployments overview + git rev-list.
func (s *Service) FleetFreshness(ctx context.Context) (FleetFreshness, error) {
	out := FleetFreshness{Hosts: []HostFreshness{}}
	head, err := s.Repo.git(ctx, "rev-parse", "HEAD")
	if err != nil {
		return out, errorf(ErrInvalid, "no HEAD yet")
	}
	out.Head = strings.TrimSpace(head)

	var model *Model
	if s.Jobs != nil {
		m, _, merr := s.Jobs.Model(ctx, "working")
		if merr == nil {
			model = m
		}
	}
	var ov DeployOverview
	if s.Deploys != nil {
		var err error
		ov, err = s.Deploys.Overview(ctx, model, time.Now())
		if err != nil {
			return out, err
		}
	}
	now := time.Now()
	for _, m := range ov.Machines {
		hf := HostFreshness{
			Host: m.Host, Commit: m.Commit, Head: out.Head,
			Behind: m.Behind, State: m.State, DeployedAt: m.DeployedAt,
		}
		if !m.DeployedAt.IsZero() {
			hf.AgeSeconds = int64(now.Sub(m.DeployedAt).Seconds())
		}
		if m.Commit != "" && out.Head != "" && m.Commit != out.Head {
			n, gerr := s.Repo.git(ctx, "rev-list", "--count", m.Commit+".."+out.Head)
			if gerr == nil {
				if v, perr := strconv.Atoi(strings.TrimSpace(n)); perr == nil {
					hf.Behind = v
				}
			} else if hf.Behind == 0 {
				hf.Error = "commit not in this working copy"
			}
		}
		out.Hosts = append(out.Hosts, hf)
	}
	return out, nil
}
