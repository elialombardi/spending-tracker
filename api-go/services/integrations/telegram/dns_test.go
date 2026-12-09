package telegram

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestUpdateDNS(t *testing.T) {
	t.Setenv("CLOUDFLARE_API_TOKEN", "test-token")
	t.Setenv("CLOUDFLARE_ZONE", "example.com")
	t.Setenv("CLOUDFLARE_DOMAINS", " a.example.com, b.example.com,missing.example.com ")
	patches := 0
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		var body string
		switch r.URL.Host {
		case "api.ipify.org":
			if r.Header.Get("Authorization") != "" {
				t.Fatal("Cloudflare credential sent to ipify")
			}
			body = "203.0.113.1\n"
		case "api.cloudflare.com":
			if r.Header.Get("Authorization") != "Bearer test-token" {
				t.Fatal("missing Cloudflare authorization")
			}
			switch r.Method + " " + r.URL.Path {
			case "GET /client/v4/zones":
				if r.URL.Query().Get("name") != "example.com" {
					t.Fatal("unexpected zone filter")
				}
				body = `{"success":true,"result":[{"id":"zone"}]}`
			case "GET /client/v4/zones/zone/dns_records":
				if r.URL.Query().Get("type") != "A" {
					t.Fatal("missing A record filter")
				}
				if r.URL.Query().Get("page") == "1" {
					body = `{"success":true,"result_info":{"total_pages":2},"result":[
						{"id":"skip","name":"other.example.com","type":"A","content":"203.0.113.2"},
						{"id":"current","name":"a.example.com","type":"A","content":"203.0.113.1"}]}`
				} else {
					body = `{"success":true,"result_info":{"total_pages":2},"result":[
						{"id":"stale","name":"b.example.com","type":"A","content":"203.0.113.2"}]}`
				}
			case "PATCH /client/v4/zones/zone/dns_records/stale":
				patches++
				var patch map[string]any
				if err := json.NewDecoder(r.Body).Decode(&patch); err != nil || len(patch) != 2 || patch["content"] != "203.0.113.1" || patch["ttl"] != float64(1) {
					t.Fatalf("unexpected patch: %v, %v", patch, err)
				}
				body = `{"success":true,"result":{}}`
			default:
				t.Fatalf("unexpected request %s %s", r.Method, r.URL)
			}
		default:
			t.Fatalf("unexpected host %s", r.URL.Host)
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
	})}
	summary, err := updateDNS(context.Background(), client)
	if err != nil || patches != 1 || summary != "1 updated, 1 already current, 1 domains without A records, 0 failed." {
		t.Fatalf("patches=%d, summary=%q, err=%v", patches, summary, err)
	}
}

func TestUpdateDNSRejectsNonIPv4BeforeCloudflare(t *testing.T) {
	t.Setenv("CLOUDFLARE_API_TOKEN", "test-token")
	t.Setenv("CLOUDFLARE_ZONE", "example.com")
	t.Setenv("CLOUDFLARE_DOMAINS", "")
	client := &http.Client{Transport: roundTripFunc(func(r *http.Request) (*http.Response, error) {
		if r.URL.Host != "api.ipify.org" {
			t.Fatal("unexpected Cloudflare call")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader("2001:db8::1"))}, nil
	})}
	if _, err := updateDNS(context.Background(), client); err == nil {
		t.Fatal("expected invalid IPv4 error")
	}
}
