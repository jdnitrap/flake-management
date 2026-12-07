package server

import (
	"net/http"
	"time"

	"github.com/TheOlympusCloud/nixos-manager/internal/core"
)

// secretRoutes add Settings → Secrets. Names and keys are for any reader;
// values go in with edit access and come out only with full access, when asked
// (tokenRoutes).
func (s *Server) secretRoutes(api *http.ServeMux) {
	sec := s.Svc.Secrets
	if sec == nil {
		return
	}
	type secretIn struct{ Host, Name, Value string }
	api.HandleFunc("GET /api/secrets", get(func(r *http.Request) (any, error) { return sec.Status(r.Context()) }))
	api.HandleFunc("PUT /api/secrets/machines/{host}", post(func(r *http.Request, in struct{ Key string }) (any, error) {
		return sec.SetMachineKey(r.Context(), r.PathValue("host"), in.Key)
	}))
	api.HandleFunc("DELETE /api/secrets/machines/{host}", post(func(r *http.Request, _ struct{}) (any, error) {
		return nil, sec.RemoveMachineKey(r.Context(), r.PathValue("host"))
	}))
	api.HandleFunc("PUT /api/secrets", post(func(r *http.Request, in secretIn) (any, error) {
		return nil, sec.Set(r.Context(), in.Host, in.Name, in.Value)
	}))
	api.HandleFunc("POST /api/secrets/delete", post(func(r *http.Request, in secretIn) (any, error) {
		return nil, sec.Delete(r.Context(), in.Host, in.Name)
	}))
	reveal := post(func(r *http.Request, in secretIn) (any, error) {
		v, err := sec.Reveal(r.Context(), in.Host, in.Name)
		return map[string]string{"value": v}, err
	})
	api.HandleFunc("POST /api/secrets/reveal", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store") // a value: kept by no browser or proxy
		reveal(w, r)
	})
	api.HandleFunc("POST /api/secrets/reencrypt", post(func(r *http.Request, _ struct{}) (any, error) {
		return nil, sec.Reencrypt(r.Context())
	}))
	api.HandleFunc("POST /api/secrets/report-tokens", post(func(r *http.Request, in struct{ Hosts []string }) (any, error) {
		hosts, err := s.Svc.StoreReportTokens(r.Context(), in.Hosts...)
		return map[string][]string{"hosts": hosts}, err
	}))
}

// meshSecretRoutes add Design B admin API over the filesystem store.
func (s *Server) meshSecretRoutes(api *http.ServeMux) {
	m := s.Svc.MeshSecrets
	if m == nil {
		m = core.OpenMeshSecrets("")
	}
	api.HandleFunc("GET /api/mesh-secrets", get(func(r *http.Request) (any, error) { return m.Status(), nil }))
	api.HandleFunc("GET /api/mesh-secrets/audit", get(func(r *http.Request) (any, error) {
		lines, err := m.AuditLines(40)
		if err != nil {
			return nil, err
		}
		return map[string]any{"lines": lines}, nil
	}))
	getSecret := get(func(r *http.Request) (any, error) {
		q := r.URL.Query()
		v, err := m.GetSecret(q.Get("scope"), q.Get("host"), q.Get("name"))
		if err != nil {
			return nil, err
		}
		return map[string]string{"value": v}, nil
	})
	api.HandleFunc("GET /api/mesh-secrets/secret", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		getSecret(w, r)
	})
	api.HandleFunc("PUT /api/mesh-secrets/secret", post(func(r *http.Request, in struct {
		Scope, Host, Name, Value string
	}) (any, error) {
		err := m.PutSecret(in.Scope, in.Host, in.Name, in.Value)
		if err == nil {
			s.Svc.AppendConsoleAudit("mesh-secret-put", in.Scope+" "+in.Host+" "+in.Name)
		}
		return nil, err
	}))
	api.HandleFunc("POST /api/mesh-secrets/secret/delete", post(func(r *http.Request, in struct {
		Scope, Host, Name string
	}) (any, error) {
		err := m.DeleteSecret(in.Scope, in.Host, in.Name)
		if err == nil {
			s.Svc.AppendConsoleAudit("mesh-secret-delete", in.Scope+" "+in.Host+" "+in.Name)
		}
		return nil, err
	}))
	api.HandleFunc("PUT /api/mesh-secrets/token", post(func(r *http.Request, in struct {
		Host, Token string
		Expires     time.Time
	}) (any, error) {
		var err error
		if in.Expires.IsZero() {
			err = m.PutToken(in.Host, in.Token)
		} else {
			err = m.PutToken(in.Host, in.Token, in.Expires)
		}
		if err == nil {
			s.Svc.AppendConsoleAudit("mesh-token-put", in.Host)
		}
		return nil, err
	}))
	api.HandleFunc("POST /api/mesh-secrets/token/delete", post(func(r *http.Request, in struct{ Host string }) (any, error) {
		err := m.DeleteToken(in.Host)
		if err == nil {
			s.Svc.AppendConsoleAudit("mesh-token-delete", in.Host)
		}
		return nil, err
	}))
}
