package claudenative

import (
	"context"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"pocketagents/internal/core"
)

func TestSendVerifiesOwnerAfterAttaching(t *testing.T) {
	const changed = "native execution changed while attaching"
	const unavailable = "Could not verify the running Claude session. No input was sent."
	missing := func(agent) []agent { return []agent{} }
	same := func(a agent) []agent { return []agent{a} }
	for _, tc := range []struct {
		name         string
		secondRows   func(agent) []agent
		repeatSecond bool
		psFails      bool
		wantReads    int
		wantError    string
	}{
		{name: "temporary list error", wantReads: 3},
		{name: "list remains unavailable", repeatSecond: true, wantReads: 3, wantError: unavailable},
		{name: "temporary empty list", secondRows: missing, wantReads: 3},
		{name: "empty list with original process still alive", secondRows: missing, repeatSecond: true, wantReads: 3, wantError: unavailable},
		{name: "temporary process start lookup error", secondRows: same, psFails: true, wantReads: 3},
		{name: "process start lookup remains unavailable", secondRows: same, psFails: true, repeatSecond: true, wantReads: 3, wantError: unavailable},
		{name: "replacement worker", secondRows: func(a agent) []agent { a.PID = os.Getppid(); return []agent{a} }, wantReads: 2, wantError: changed},
		{name: "replacement job", secondRows: func(a agent) []agent { a.ID = "another-job"; return []agent{a} }, wantReads: 2, wantError: changed},
		{name: "interactive owner", secondRows: func(a agent) []agent { a.Kind = "interactive"; return []agent{a} }, wantReads: 2, wantError: changed},
		{name: "same owner now waiting", secondRows: func(a agent) []agent { a.Status = "waiting"; return []agent{a} }, wantReads: 2, wantError: "native dialog is waiting"},
		{name: "historical row before live owner", secondRows: func(a agent) []agent {
			dead := a
			dead.PID = 0
			dead.ID = "old-job"
			return []agent{dead, a}
		}, wantReads: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p, owner, att := terminalFixture(t)
			list := func(rows []agent) string {
				data, err := json.Marshal(rows)
				if err != nil {
					t.Fatal(err)
				}
				return "printf '%s\\n' " + shellQuote(string(data))
			}
			listOwner := list([]agent{owner})
			second, later := "exit 1", listOwner
			if tc.secondRows != nil {
				second = list(tc.secondRows(owner))
			}
			if tc.repeatSecond {
				later = second
			}
			// A changed owner is deliberately followed by the original owner:
			// retrying a confirmed mismatch would write into a stale terminal.
			visitsPath := filepath.Join(p.profile.Home, "visits")
			visits := shellQuote(visitsPath)
			if tc.psFails {
				realPS, err := exec.LookPath("ps")
				if err != nil {
					t.Fatal(err)
				}
				pattern := "xx"
				if tc.repeatSecond {
					pattern = "xx*"
				}
				ps := "#!/bin/sh\ncase $(cat " + visits + " 2>/dev/null) in " + pattern + ") exit 1;; esac\nexec " + shellQuote(realPS) + " \"$@\"\n"
				if err := os.WriteFile(filepath.Join(p.profile.Home, "ps"), []byte(ps), 0700); err != nil {
					t.Fatal(err)
				}
				t.Setenv("PATH", p.profile.Home+string(os.PathListSeparator)+os.Getenv("PATH"))
			}
			script := "#!/bin/sh\n[ \"$1\" = agents ] || exit 99\n" +
				"printf x >> " + visits + "\ncase $(cat " + visits + ") in\n" +
				"x) " + listOwner + ";;\nxx) " + second + ";;\n*) " + later + ";;\nesac\n"
			if err := os.WriteFile(p.profile.Binary, []byte(script), 0700); err != nil {
				t.Fatal(err)
			}
			a := core.Action{Kind: "send", NativeID: owner.SessionID, ExecutionID: executionID(owner), Text: "fixture prompt"}
			result, err := p.Execute(context.Background(), a)
			if tc.wantError == "" {
				if err != nil || result.Status != "submitted" {
					t.Errorf("send returned status %q, error %v", result.Status, err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.wantError) || result.Status == "submitted" {
				t.Errorf("wanted rejection matching %q; got status %q, error %v", tc.wantError, result.Status, err)
			}
			calls, err := os.ReadFile(visitsPath)
			if err != nil || len(calls) != tc.wantReads {
				t.Errorf("got %d native list calls, want %d (%v)", len(calls), tc.wantReads, err)
			}
			wantInput := ""
			if tc.wantError == "" {
				wantInput = "\x1b[200~" + a.Text + "\x1b[201~\r"
			}
			input, err := os.ReadFile(att.file.Name())
			if err != nil || string(input) != wantInput {
				t.Fatalf("got native input %q, want %q (%v)", input, wantInput, err)
			}
		})
	}
}

func TestReusingAttachmentWaitsForFirstOutput(t *testing.T) {
	p, owner, att := terminalFixture(t)
	id := executionID(owner)
	att.ready = make(chan struct{})
	att.output = nil
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	if got, err := p.attach(ctx, owner, id); err == nil || got != nil {
		t.Fatalf("unready attachment returned after cancellation: %v, %v", got != nil, err)
	}
	close(att.ready)
	got, err := p.attach(context.Background(), owner, id)
	if err != nil || got != att {
		t.Fatalf("ready connection was not reused: %v", err)
	}
}

func TestTerminalInputWaitsForFirstOutput(t *testing.T) {
	p, owner, att := terminalFixture(t)
	att.ready = make(chan struct{})
	att.output = nil
	// Navigation needs no screen token, but still requires a ready attachment.
	action := core.Action{Kind: "terminal_input", NativeID: owner.SessionID, ExecutionID: executionID(owner), TerminalID: att.terminalID, Text: "\x1b[B"}
	ctx, cancel := context.WithTimeout(context.Background(), time.Second)
	defer cancel()
	if result, err := p.Execute(ctx, action); err == nil || result.Status == "submitted" {
		t.Errorf("unready terminal accepted a key: %v, %v", result.Status, err)
	}
	close(att.ready)
	before, err := os.ReadFile(att.file.Name())
	if err != nil || len(before) != 0 {
		t.Fatalf("input before user retried: %q (%v)", before, err)
	}
	result, err := p.Execute(context.Background(), action)
	if err != nil || result.Status != "submitted" {
		t.Fatalf("ready terminal rejected a key: %v, %v", result.Status, err)
	}
	after, err := os.ReadFile(att.file.Name())
	if err != nil || string(after) != action.Text {
		t.Fatalf("input after user retried: %q (%v)", after, err)
	}
}
