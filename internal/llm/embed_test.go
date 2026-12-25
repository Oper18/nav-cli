package llm

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func TestEmbedRetryDelay(t *testing.T) {
	nebius := errors.New(`embed: status 429: ... Retry the request after 3 sec. If you need more quota ...`)
	within := func(got, min, max time.Duration) bool { return got >= min && got <= max }

	if d := embedRetryDelay(nebius, 0); !within(d, 3*time.Second, 4*time.Second) {
		t.Errorf("first retry with 3s hint = %s, want ~3s", d)
	}
	if d := embedRetryDelay(nebius, 3); !within(d, 24*time.Second, 30*time.Second) {
		t.Errorf("4th retry = %s, want backoff ~24s", d)
	}
	long := errors.New("Retry after 600 sec")
	if d := embedRetryDelay(long, 0); !within(d, embedRateLimitDelay, embedRateLimitDelay*5/4) {
		t.Errorf("huge hint = %s, want capped at %s", d, embedRateLimitDelay)
	}
	if d := embedRetryDelay(errors.New("embed: status 429: busy"), 40); d > embedRateLimitDelay*5/4 {
		t.Errorf("large attempt = %s, want capped", d)
	}
}

func TestEmbedSendsProviderPreference(t *testing.T) {
	var got map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_ = json.NewDecoder(r.Body).Decode(&got)
		_, _ = w.Write([]byte(`{"data":[{"index":0,"embedding":[1]}]}`))
	}))
	defer srv.Close()

	c := NewClient("k", "m", nil, time.Second, time.Second)
	c.baseURL = srv.URL
	if _, err := c.Embed(context.Background(), "e", []string{"x"}); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["provider"]; ok {
		t.Error("provider sent although none configured")
	}

	c.SetEmbedProviders([]string{"deepinfra", "siliconflow"})
	if _, err := c.Embed(context.Background(), "e", []string{"x"}); err != nil {
		t.Fatal(err)
	}
	prov, _ := got["provider"].(map[string]any)
	only, _ := prov["only"].([]any)
	order, _ := prov["order"].([]any)
	if len(only) != 2 || only[0] != "deepinfra" || len(order) != 2 || order[1] != "siliconflow" {
		t.Errorf("provider = %v, want only/order [deepinfra siliconflow]", prov)
	}
}
