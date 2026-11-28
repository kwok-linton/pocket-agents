package hub

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"pocketagents/internal/config"
	"strings"
	"testing"
	"time"
)

func browserRequest(h *Hub, method, path, body string, cookie *http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, "https://hub.example"+path, strings.NewReader(body))
	r.Header.Set("Origin", "https://hub.example")
	if cookie != nil {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	h.Handler(http.NotFoundHandler()).ServeHTTP(w, r)
	return w
}

func TestBrowserLoginPersistsAcrossHubRestartAndRenewsCookie(t *testing.T) {
	h := testHub(t)
	h.C.PublicURL = "https://hub.example"
	w := browserRequest(h, "POST", "/api/login", `{"token":"`+h.Owner+`"}`, nil)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	cookie := w.Result().Cookies()[0]
	if cookie.MaxAge != 400*24*3600 || !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode {
		t.Fatal("login cookie must be durable and retain its protections")
	}
	grant, err := h.loadBrowserLogin(config.Hash(cookie.Value))
	if err != nil || !grant.Persistent || grant.ExpiresAt != nil {
		t.Fatal("browser grant still expires", grant, err)
	}
	restarted, err := New(h.C, h.S)
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/bootstrap", "/api/devices", "/api/clients"} {
		w = browserRequest(restarted, "GET", path, "", cookie)
		if w.Code != 200 {
			t.Fatal(path, w.Code, w.Body.String())
		}
		renewed := w.Result().Cookies()
		if len(renewed) != 1 || renewed[0].Value != cookie.Value || renewed[0].MaxAge != 400*24*3600 {
			t.Fatal("normal authenticated reads must renew browser retention", path)
		}
		if path == "/api/clients" {
			var clients []browserClient
			if json.Unmarshal(w.Body.Bytes(), &clients) != nil || len(clients) != 1 || clients[0].ExpiresAt != nil {
				t.Fatal("persistent login must display without an expiry", w.Body.String())
			}
		}
	}
	w = browserRequest(h, "POST", "/api/logout", "", cookie)
	if w.Code != 200 {
		t.Fatal(w.Code, w.Body.String())
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 || cookies[0].MaxAge != -1 {
		t.Fatal("logout must only clear the browser cookie")
	}
	w = browserRequest(h, "GET", "/api/devices", "", cookie)
	if w.Code != 401 || len(w.Result().Cookies()) != 0 {
		t.Fatal("logout did not revoke the persistent grant", w.Code)
	}
	r := httptest.NewRequest("GET", "/api/events/ws", nil)
	r.AddCookie(cookie)
	if h.authenticated(r) {
		t.Fatal("logged-out websocket remains authenticated")
	}
}

func TestLegacyLoginUpgradeNeverRestoresExpiredOrRevokedGrants(t *testing.T) {
	for _, test := range []struct {
		name   string
		expiry time.Time
		reason string
	}{
		{"valid", time.Now().Add(time.Hour), ""},
		{"expired", time.Now().Add(-time.Hour), "expired"},
		{"revoked", time.Time{}, "invalid"},
	} {
		t.Run(test.name, func(t *testing.T) {
			h := testHub(t)
			h.C.PublicURL = "https://hub.example"
			cookie := &http.Cookie{Name: "pocket_session", Value: "legacy-" + test.name}
			hash := config.Hash(cookie.Value)
			if test.name != "revoked" {
				if err := h.S.Put("auth:"+hash, test.expiry); err != nil {
					t.Fatal(err)
				}
			}
			w := browserRequest(h, "GET", "/api/bootstrap", "", cookie)
			var got struct {
				Authenticated bool   `json:"authenticated"`
				Reason        string `json:"reason"`
			}
			if w.Code != 200 || json.Unmarshal(w.Body.Bytes(), &got) != nil {
				t.Fatal(w.Code, w.Body.String())
			}
			if got.Authenticated != (test.reason == "") || got.Reason != test.reason {
				t.Fatal(got)
			}
			if test.reason != "" {
				if len(w.Result().Cookies()) != 0 {
					t.Fatal("invalid login renewed")
				}
				w = browserRequest(h, "GET", "/api/devices", "", cookie)
				if w.Code != 401 || !strings.Contains(w.Body.String(), `"reason":"`+test.reason+`"`) {
					t.Fatal(w.Code, w.Body.String())
				}
				return
			}
			grant, err := h.loadBrowserLogin(hash)
			if err != nil || !grant.Persistent || grant.ExpiresAt != nil {
				t.Fatal("valid legacy grant was not upgraded", grant, err)
			}
			w = browserRequest(h, "DELETE", "/api/clients/"+hash, "", cookie)
			if w.Code != 200 {
				t.Fatal(w.Code, w.Body.String())
			}
			w = browserRequest(h, "GET", "/api/devices", "", cookie)
			if w.Code != 401 {
				t.Fatal("revoked migrated grant accepted")
			}
		})
	}
}

func TestAuthReadFailureDoesNotPretendBrowserLoggedOut(t *testing.T) {
	h := testHub(t)
	h.S.Close()
	cookie := &http.Cookie{Name: "pocket_session", Value: "existing-login"}
	for _, path := range []string{"/api/bootstrap", "/api/devices"} {
		w := browserRequest(h, "GET", path, "", cookie)
		if w.Code != 503 || strings.Contains(w.Body.String(), `"authenticated":false`) || len(w.Result().Cookies()) != 0 {
			t.Fatal("storage outage must not become logout", w.Code, w.Body.String())
		}
	}
}

func TestMalformedRecordsNeverBecomePermanentLogins(t *testing.T) {
	for _, raw := range []string{`null`, `{}`, `{"persistent":false}`, `"0001-01-01T00:00:00Z"`, `{"persistent":true,"expiresAt":"2020-01-01T00:00:00Z"}`} {
		if _, err := decodeBrowserLogin([]byte(raw)); err == nil {
			t.Fatal("invalid grant accepted", raw)
		}
	}
}
