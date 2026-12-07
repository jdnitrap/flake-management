package core

import (
	"context"
	"net"
	"os"
	"strings"
	"time"
)

// DNSProbe is one nameserver check.
type DNSProbe struct {
	Server string `json:"server"`
	OK     bool   `json:"ok"`
	Err    string `json:"err,omitempty"`
}

// SubstituterProbe is one binary-cache / substituter reachability check.
type SubstituterProbe struct {
	URL string `json:"url"`
	OK  bool   `json:"ok"`
	Err string `json:"err,omitempty"`
}

// OpsHealth is GET /api/ops-health.
type OpsHealth struct {
	DNS          []DNSProbe         `json:"dns"`
	Substituters []SubstituterProbe `json:"substituters"`
}

// OpsHealth probes CheckDNS resolvers and NIXMGR_SUBSTITUTERS (or cache.nixos.org).
func (s *Service) OpsHealth(ctx context.Context) OpsHealth {
	out := OpsHealth{DNS: []DNSProbe{}, Substituters: []SubstituterProbe{}}
	var resolvers []string
	if s.Jobs != nil {
		resolvers = s.Jobs.CheckDNS
	}
	if len(resolvers) == 0 {
		resolvers = []string{"1.1.1.1", "8.8.8.8"}
	}
	for _, srv := range resolvers {
		out.DNS = append(out.DNS, probeDNS(ctx, srv, "cache.nixos.org"))
	}
	subs := ParseSubstituters(os.Getenv("NIXMGR_SUBSTITUTERS"))
	if len(subs) == 0 {
		subs = []string{"https://cache.nixos.org"}
	}
	for _, u := range subs {
		out.Substituters = append(out.Substituters, probeSubstituter(ctx, u))
	}
	return out
}

// ParseSubstituters splits NIXMGR_SUBSTITUTERS (comma or space separated URLs).
func ParseSubstituters(v string) []string {
	var out []string
	for _, p := range strings.FieldsFunc(v, func(r rune) bool { return r == ',' || r == ' ' || r == '\n' || r == '\t' }) {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out
}

func probeDNS(ctx context.Context, server, host string) DNSProbe {
	p := DNSProbe{Server: server}
	r := &net.Resolver{
		PreferGo: true,
		Dial: func(ctx context.Context, network, address string) (net.Conn, error) {
			d := net.Dialer{Timeout: 3 * time.Second}
			return d.DialContext(ctx, "udp", net.JoinHostPort(server, "53"))
		},
	}
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	_, err := r.LookupHost(cctx, host)
	if err != nil {
		p.Err = err.Error()
		return p
	}
	p.OK = true
	return p
}

func probeSubstituter(ctx context.Context, rawURL string) SubstituterProbe {
	p := SubstituterProbe{URL: rawURL}
	host := rawURL
	host = strings.TrimPrefix(host, "https://")
	host = strings.TrimPrefix(host, "http://")
	if i := strings.IndexAny(host, "/:"); i >= 0 {
		host = host[:i]
	}
	if host == "" {
		p.Err = "empty host"
		return p
	}
	cctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var d net.Dialer
	conn, err := d.DialContext(cctx, "tcp", net.JoinHostPort(host, "443"))
	if err != nil {
		// try 80
		conn, err = d.DialContext(cctx, "tcp", net.JoinHostPort(host, "80"))
		if err != nil {
			p.Err = err.Error()
			return p
		}
	}
	_ = conn.Close()
	p.OK = true
	return p
}
