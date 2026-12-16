package telegram

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/elialombardi/spending-tracker/api-go/spending-tracker.go/services/productivity/notes"
)

func TestListenerDispatchAndOffset(t *testing.T) {
	t.Setenv("CLOUDFLARE_API_TOKEN", "")
	client, err := New("123:test", "42")
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	polls, replies, created, linked := 0, 0, 0, 0
	client.http.Transport = roundTripFunc(func(r *http.Request) (*http.Response, error) {
		body := `{"ok":true}`
		switch r.URL.Path {
		case "/bot123:test/getUpdates":
			polls++
			var payload struct{ Offset int64 }
			if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
				t.Error(err)
			}
			if polls == 1 {
				body = `{"ok":true,"result":[
					{"update_id":10,"message":{"chat":{"id":43},"text":"/update_dns"}},
					{"update_id":11,"message":{"chat":{"id":42},"text":"/unknown"}},
					{"update_id":12,"message":{"chat":{"id":42},"text":"update_dns"}},
					{"update_id":13,"message":{"chat":{"id":42},"text":"/update_dns"}},
					{"update_id":14,"message":{"chat":{"id":43},"text":"/add_note diary Work | Unauthorized"}},
					{"update_id":15,"message":{"chat":{"id":42},"text":"/add_note diary Home/Trips | Walk\nFirst line\nSecond line"}},
					{"update_id":16,"message":{"chat":{"id":44,"type":"group"},"text":"/calendar ignored"}},
					{"update_id":17,"message":{"chat":{"id":43,"type":"private"},"text":"/calendar code"}}]}`
			} else {
				if payload.Offset != 18 {
					t.Errorf("next offset = %d, want 18", payload.Offset)
				}
				cancel()
				return nil, context.Canceled
			}
		case "/bot123:test/sendMessage":
			var msg struct {
				ChatID string `json:"chat_id"`
			}
			if err := json.NewDecoder(r.Body).Decode(&msg); err != nil {
				t.Error(err)
			}
			if (replies < 3 && msg.ChatID != "42") || (replies == 3 && msg.ChatID != "43") {
				t.Errorf("unexpected reply destination: %s", msg.ChatID)
			}
			replies++
		default:
			return nil, fmt.Errorf("unexpected method %s", r.URL.Path)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	done, err := client.StartListener(ctx, func(_ context.Context, path string, req notes.CreateNoteRequest) (*notes.NoteResponse, error) {
		created++
		if path != "Home/Trips" || req.Title != "Walk" || req.Content != "First line\nSecond line" || req.Type != "diary" {
			t.Errorf("unexpected note: %s %+v", path, req)
		}
		return &notes.NoteResponse{ID: 1, Type: req.Type}, nil
	}, func(_ context.Context, code, chat string) error {
		linked++
		if code != "code" || chat != "43" {
			t.Errorf("unexpected link %s for %s", code, chat)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(3 * time.Second):
		t.Fatal("listener did not stop")
	}
	if polls != 2 || replies != 4 || created != 1 || linked != 1 {
		t.Fatalf("got %d polls, %d replies, %d notes, %d links; want 2, 4, 1, 1", polls, replies, created, linked)
	}
}

func TestNoteCommandFields(t *testing.T) {
	for _, tt := range []struct{ args, kind, url, description string }{
		{"buy_list Home | Milk", "buy_list", "", ""},
		{"tasks_list Home | Clean\nBefore dinner", "tasks_list", "", "Before dinner"},
		{"links Home | Recipe\nhttps://example.com\nTry next week", "links", "https://example.com", "Try next week"},
	} {
		_, req, err := parseNote(tt.args)
		if err != nil || req.Type != tt.kind || req.URL != tt.url || (tt.description != "" && (req.Description == nil || *req.Description != tt.description)) {
			t.Errorf("parse %q: %+v, %v", tt.args, req, err)
		}
	}
	for _, args := range []string{"unknown Home | Title", "links Home | Missing URL", "diary Home | ", "buy_list | Milk"} {
		if _, _, err := parseNote(args); err == nil {
			t.Errorf("accepted invalid command: %s", args)
		}
	}
}
