package hub

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"pocketagents/internal/core"
	"pocketagents/internal/workspacefiles"
)

func TestFilesRequireOwnerAndSameOrigin(t *testing.T) {
	h := testHub(t)
	handler := h.Handler(http.NotFoundHandler())
	for _, path := range []string{"/api/sessions/example/files", "/api/devices/example/files"} {
		r := httptest.NewRequest("POST", path, strings.NewReader("payload"))
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 401 {
			t.Fatalf("%s unauthenticated returned %d", path, w.Code)
		}
		r.Header.Set("Authorization", "Bearer "+h.Owner)
		r.Header.Set("Origin", "https://foreign.example")
		w = httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != 403 {
			t.Fatalf("%s cross-origin upload returned %d", path, w.Code)
		}
	}
	r := httptest.NewRequest("GET", "/api/sessions/example/files", nil)
	w := httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 401 {
		t.Fatalf("unauthenticated listing returned %d", w.Code)
	}
	r = httptest.NewRequest("GET", "/api/sessions/missing/file?path=secret", nil)
	r.Header.Set("Authorization", "Bearer "+h.Owner)
	w = httptest.NewRecorder()
	handler.ServeHTTP(w, r)
	if w.Code != 404 {
		t.Fatalf("missing session returned %d", w.Code)
	}
}

type firstMessageProvider struct {
	recoveryProvider
	first chan core.Action
}

func (p *firstMessageProvider) Execute(ctx context.Context, a core.Action) (core.Result, error) {
	p.first <- a
	return p.recoveryProvider.Execute(ctx, a)
}

func TestCreateWithFirstImageInNewWorkspace(t *testing.T) {
	p := &firstMessageProvider{first: make(chan core.Action, 1)}
	rig := openRecoveryRig(t, t.TempDir(), p, false)
	project := filepath.Join(rig.n.C.DataDir, "new project")
	if err := os.Mkdir(project, 0700); err != nil {
		t.Fatal(err)
	}
	var photo bytes.Buffer
	if err := png.Encode(&photo, image.NewRGBA(image.Rect(0, 0, 1, 1))); err != nil {
		t.Fatal(err)
	}
	upload := func(cwd string) *http.Response {
		t.Helper()
		q := url.Values{"cwd": {cwd}, "name": {"首张 & 01.png"}, "uploadId": {"first-message-image-01"}}
		path := "/api/devices/" + rig.n.C.NodeID + "/files?" + q.Encode()
		req, err := http.NewRequest("POST", rig.server.URL+path, bytes.NewReader(photo.Bytes()))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("Authorization", "Bearer "+rig.h.Owner)
		res, err := rig.server.Client().Do(req)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { res.Body.Close() })
		return res
	}
	if outside := upload(t.TempDir()); outside.StatusCode < 400 {
		t.Fatal("uploaded outside the configured roots")
	}
	res := upload(project)
	var entry workspacefiles.Entry
	if res.StatusCode != 200 || json.NewDecoder(res.Body).Decode(&entry) != nil || entry.Name != "首张 & 01.png" {
		t.Fatal("upload did not return the selected photo", res.StatusCode, entry)
	}
	path := filepath.Join(project, entry.Path)
	content, err := os.ReadFile(path)
	if err != nil || !bytes.Equal(content, photo.Bytes()) || p.calls.Load() != 0 {
		t.Fatal("upload must stage the photo before starting the agent", err)
	}
	a := core.Action{ID: "create-with-first-image", NodeID: rig.n.C.NodeID, Provider: "codex", Profile: "default", Kind: "create", Cwd: project, Files: []string{path}}
	result, code, err := recoveryRequest(rig, "POST", "/api/actions", a)
	if err != nil || code != 200 || result.Status != "accepted" {
		t.Fatal("create with only a photo", result, code, err)
	}
	got := <-p.first
	canonical, err := filepath.EvalSymlinks(path)
	if err != nil || got.Kind != "create" || len(got.InputFiles) != 1 || got.InputFiles[0].Path != canonical || got.InputFiles[0].MIME != "image/png" || !strings.Contains(got.Text, canonical) {
		t.Fatal("first native request lost the image or its file reference", got.InputFiles, err)
	}
}
