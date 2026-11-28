package hub

import (
	"database/sql"
	"encoding/json"
	"errors"
	"net/http"
	"pocketagents/internal/config"
	"time"
)

// Browser grants have no application deadline. Only logout or revocation
// removes them. A legacy timestamp is still read so expired grants stay expired.
type browserLogin struct {
	Persistent bool       `json:"persistent,omitempty"`
	ExpiresAt  *time.Time `json:"expiresAt,omitempty"`
}

func decodeBrowserLogin(data []byte) (browserLogin, error) {
	var legacy time.Time
	if json.Unmarshal(data, &legacy) == nil && !legacy.IsZero() {
		return browserLogin{ExpiresAt: &legacy}, nil
	}
	var login browserLogin
	if json.Unmarshal(data, &login) == nil && login.Persistent && login.ExpiresAt == nil {
		return login, nil
	}
	return browserLogin{}, errors.New("invalid browser login record")
}

func (login browserLogin) active() bool {
	return login.Persistent || (login.ExpiresAt != nil && time.Now().Before(*login.ExpiresAt))
}

func (h *Hub) loadBrowserLogin(hash string) (browserLogin, error) {
	var data []byte
	if err := h.S.DB.QueryRow("SELECT value FROM kv WHERE key=?", "auth:"+hash).Scan(&data); err != nil {
		return browserLogin{}, err
	}
	return decodeBrowserLogin(data)
}

// A read failure is not a logout. HTTP callers return 503 and the phone keeps
// its login; websocket checks fail closed until a fresh connection succeeds.
func (h *Hub) authenticate(r *http.Request) (bool, string, error) {
	if b := bearer(r); b != "" && equal(config.Hash(b), config.Hash(h.Owner)) {
		return true, "", nil
	}
	cookie, err := r.Cookie("pocket_session")
	if err != nil || cookie.Value == "" {
		return false, "missing", nil
	}
	hash := config.Hash(cookie.Value)
	login, err := h.loadBrowserLogin(hash)
	if errors.Is(err, sql.ErrNoRows) {
		return false, "invalid", nil
	}
	if err != nil {
		return false, "", err
	}
	if !login.active() {
		return false, "expired", nil
	}
	if !login.Persistent {
		data, _ := json.Marshal(browserLogin{Persistent: true})
		// UPDATE cannot resurrect a grant deleted concurrently by logout or
		// revocation. Never upsert an existing browser credential here.
		result, err := h.S.DB.Exec("UPDATE kv SET value=? WHERE key=?", data, "auth:"+hash)
		if err != nil {
			return false, "", err
		}
		n, err := result.RowsAffected()
		if err != nil {
			return false, "", err
		}
		if n == 0 {
			return false, "invalid", nil
		}
	}
	h.touchClient(r, hash, nil)
	return true, "", nil
}

func (h *Hub) authenticated(r *http.Request) bool {
	ok, _, err := h.authenticate(r)
	return err == nil && ok
}

func (h *Hub) renewBrowserCookie(w http.ResponseWriter, r *http.Request) {
	// Bearer-authenticated CLI requests must not turn an unrelated cookie
	// into a browser login. Cookies are renewed only after cookie validation.
	if bearer(r) == "" && r.URL.Path != "/api/logout" {
		if cookie, err := r.Cookie("pocket_session"); err == nil {
			h.sessionCookie(w, r, cookie.Value)
		}
	}
}
