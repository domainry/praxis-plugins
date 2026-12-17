package governance

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"sync"
	"time"
)

// Only Control redeems the short-lived ticket. The browser never supplies file
// contents, paths, commands or credentials to the runtime.
type delivery struct {
	caller                          CallerIdentity
	key, digest, workspace, runtime string
	expires                         time.Time
}
type deliveries struct {
	mu      sync.Mutex
	pending map[string]delivery
}

func (d *deliveries) issue(v delivery) (string, error) {
	d.mu.Lock()
	defer d.mu.Unlock()
	now := time.Now()
	if d.pending == nil {
		d.pending = make(map[string]delivery)
	}
	for k, p := range d.pending {
		if !p.expires.After(now) {
			delete(d.pending, k)
		}
	}
	if len(d.pending) >= 4096 {
		return "", errUnavailable
	}
	var nonce [32]byte
	rand.Read(nonce[:])
	token := hex.EncodeToString(nonce[:])
	v.expires = now.Add(time.Minute)
	d.pending[token] = v
	return token, nil
}

func (s *Store) redeemDelivery(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	var req struct{ Ticket, Tenant, User, Workspace, Runtime string }
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	dec.DisallowUnknownFields()
	if dec.Decode(&req) != nil || len(req.Ticket) != 64 {
		w.WriteHeader(400)
		return
	}
	s.deliveries.mu.Lock()
	v, ok := s.deliveries.pending[req.Ticket]
	delete(s.deliveries.pending, req.Ticket)
	s.deliveries.mu.Unlock()
	if !ok || !v.expires.After(time.Now()) || v.caller.TenantID != req.Tenant || v.caller.UserID != req.User || v.workspace != req.Workspace || v.runtime != req.Runtime {
		w.WriteHeader(403)
		return
	}
	manifest, files, err := s.approved(v.caller, v.key, v.digest)
	if err != nil {
		w.WriteHeader(403)
		return
	}
	plan := map[string]any{"key": v.key, "digest": v.digest, "kind": manifest.Kind, "version": manifest.Version}
	switch manifest.Kind {
	case KindSkill:
		plan["skill"] = files["SKILL.md"]
	case KindMCP:
		// The image supplies trusted per-digest server bindings. Never distribute
		// server secrets or executable arguments from a submitted manifest.
		var raw string
		if s.db.QueryRowContext(r.Context(), "SELECT tools_json FROM plugin_installations WHERE tenant_id=$1 AND user_id=$2 AND plugin_key=$3 AND package_sha256=$4", req.Tenant, req.User, v.key, v.digest).Scan(&raw) != nil {
			w.WriteHeader(403)
			return
		}
		var tools map[string]string
		if json.Unmarshal([]byte(raw), &tools) != nil || len(tools) == 0 {
			w.WriteHeader(403)
			return
		}
		plan["tools"] = tools
	default:
		w.WriteHeader(400)
		return
	}
	writeJSON(w, 200, plan)
}
