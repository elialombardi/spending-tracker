package telegram

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func publicIPv4(ctx context.Context, client *http.Client) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, "https://api.ipify.org", nil)
	if err != nil {
		return "", err
	}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("ipify returned HTTP %d", resp.StatusCode)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 65))
	if err != nil {
		return "", err
	}
	ip, err := netip.ParseAddr(strings.TrimSpace(string(body)))
	if len(body) > 64 || err != nil || !ip.Is4() {
		return "", errors.New("ipify did not return an IPv4 address")
	}
	return ip.String(), nil
}

type cfResponse[T any] struct {
	Success bool `json:"success"`
	Result  T    `json:"result"`
	Info    struct {
		TotalPages int `json:"total_pages"`
	} `json:"result_info"`
}

func cloudflareRequest[T any](ctx context.Context, client *http.Client, token, method, path string, body []byte) (result cfResponse[T], err error) {
	req, err := http.NewRequestWithContext(ctx, method, "https://api.cloudflare.com/client/v4"+path, bytes.NewReader(body))
	if err != nil {
		return result, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := client.Do(req)
	if err != nil {
		return result, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return result, fmt.Errorf("Cloudflare returned HTTP %d", resp.StatusCode)
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(&result); err != nil || !result.Success {
		return result, errors.New("Cloudflare did not return a successful response")
	}
	return result, nil
}

func updateDNS(ctx context.Context, client *http.Client) (string, error) {
	token := strings.TrimSpace(os.Getenv("CLOUDFLARE_API_TOKEN"))
	zone := strings.TrimSpace(os.Getenv("CLOUDFLARE_ZONE"))
	if token == "" || zone == "" {
		return "", errors.New("CLOUDFLARE_API_TOKEN and CLOUDFLARE_ZONE are required")
	}
	domains := strings.TrimSpace(os.Getenv("CLOUDFLARE_DOMAINS"))
	if domains == "" {
		domains = "sub1.example.com,sub2.example.com"
	}
	targets := make(map[string]bool)
	for _, name := range strings.Split(domains, ",") {
		if name = strings.ToLower(strings.TrimSpace(name)); name != "" {
			targets[name] = false
		}
	}
	if len(targets) == 0 {
		return "", errors.New("CLOUDFLARE_DOMAINS contains no domains")
	}
	ip, err := publicIPv4(ctx, client)
	if err != nil {
		return "", fmt.Errorf("get public IPv4: %w", err)
	}
	type zoneRecord struct{ ID string }
	zones, err := cloudflareRequest[[]zoneRecord](ctx, client, token, http.MethodGet, "/zones?name="+url.QueryEscape(zone), nil)
	if err != nil {
		return "", fmt.Errorf("find Cloudflare zone: %w", err)
	}
	if len(zones.Result) != 1 || zones.Result[0].ID == "" {
		return "", errors.New("expected exactly one accessible Cloudflare zone matching CLOUDFLARE_ZONE")
	}
	base := "/zones/" + url.PathEscape(zones.Result[0].ID) + "/dns_records"
	patch, err := json.Marshal(struct {
		Content string `json:"content"`
		TTL     int    `json:"ttl"`
	}{ip, 1})
	if err != nil {
		return "", err
	}
	updated, unchanged, failed := 0, 0, 0
	var firstErr error
	type record struct{ ID, Type, Name, Content string }
	for page := 1; ; page++ {
		records, err := cloudflareRequest[[]record](ctx, client, token, http.MethodGet, base+"?type=A&order=name&page="+strconv.Itoa(page), nil)
		if err != nil || records.Result == nil {
			if err == nil {
				err = errors.New("missing record list")
			}
			return fmt.Sprintf("%d updated before listing failed.", updated), fmt.Errorf("list A records: %w", err)
		}
		for _, r := range records.Result {
			name := strings.ToLower(r.Name)
			if _, wanted := targets[name]; !wanted || r.Type != "A" {
				continue
			}
			targets[name] = true
			if r.Content == ip {
				unchanged++
				continue
			}
			// PATCH leaves the proxy flag and other record settings intact.
			if _, err := cloudflareRequest[json.RawMessage](ctx, client, token, http.MethodPatch, base+"/"+url.PathEscape(r.ID), patch); err != nil {
				failed++
				if firstErr == nil {
					firstErr = fmt.Errorf("update %s: %w", name, err)
				}
			} else {
				updated++
			}
		}
		if page >= records.Info.TotalPages {
			break
		}
	}
	missing := 0
	for _, found := range targets {
		if !found {
			missing++
		}
	}
	return fmt.Sprintf("%d updated, %d already current, %d domains without A records, %d failed.", updated, unchanged, missing, failed), firstErr
}
