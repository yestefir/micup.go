package bot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/yestefir/micup.go/v2/internal/model"
	"github.com/yestefir/micup.go/v2/internal/rest"
)

func TestGuildSyncConcurrencyAndRetry(t *testing.T) {
	var active, maxActive, limited atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		n := active.Add(1)
		defer active.Add(-1)
		for old := maxActive.Load(); n > old; old = maxActive.Load() {
			if maxActive.CompareAndSwap(old, n) {
				break
			}
		}
		time.Sleep(5 * time.Millisecond)
		if r.URL.Path == "/v1/applications/app/guilds/1/commands" && limited.Add(1) <= 5 {
			w.WriteHeader(http.StatusTooManyRequests)
			fmt.Fprint(w, `{"retry_after":0.01}`)
			return
		}
		fmt.Fprint(w, `[]`)
	}))
	defer server.Close()
	client, err := rest.New(rest.Config{BaseURL: server.URL, Token: "test-token", HTTP: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	b := &Bot{REST: client, ApplicationID: "app"}
	if err := b.Slash("ping", "Ping", func(context.Context, model.Interaction) error { return nil }); err != nil {
		t.Fatal(err)
	}
	started := time.Now()
	if err := b.SetGuildsSlashCommands(context.Background(), []string{"1", "2", "3", "4"}, GuildSlashSyncOptions{Concurrency: 2, MaxRetries: 1}); err != nil {
		t.Fatal(err)
	}
	if limited.Load() != 6 {
		t.Fatalf("rate-limited guild attempts = %d", limited.Load())
	}
	if time.Since(started) < 50*time.Millisecond {
		t.Fatal("retry delay was not respected")
	}
	if maxActive.Load() > 2 || maxActive.Load() < 2 {
		t.Fatalf("maximum concurrent requests = %d", maxActive.Load())
	}
}

func TestGuildSyncCancellationAndValidation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusTooManyRequests)
		fmt.Fprint(w, `{"retry_after":60}`)
	}))
	defer server.Close()
	client, err := rest.New(rest.Config{BaseURL: server.URL, Token: "test-token", HTTP: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	b := &Bot{REST: client, ApplicationID: "app"}
	if err := b.Slash("ping", "Ping", func(context.Context, model.Interaction) error { return nil }); err != nil {
		t.Fatal(err)
	}
	if err := b.SetGuildsSlashCommands(context.Background(), []string{"1", "1"}, GuildSlashSyncOptions{}); err == nil {
		t.Fatal("duplicate guild accepted")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 40*time.Millisecond)
	defer cancel()
	start := time.Now()
	err = b.SetGuildsSlashCommands(ctx, []string{"1", "2"}, GuildSlashSyncOptions{Concurrency: 1})
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("error = %v", err)
	}
	if time.Since(start) > time.Second {
		t.Fatal("cancellation was not prompt")
	}
}
