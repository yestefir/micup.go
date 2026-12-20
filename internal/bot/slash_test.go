package bot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yestefir/micup.go/v2/internal/events"
	"github.com/yestefir/micup.go/v2/internal/gateway"
	"github.com/yestefir/micup.go/v2/internal/model"
	"github.com/yestefir/micup.go/v2/internal/rest"
)

func TestSlashRegistrationAndDispatch(t *testing.T) {
	var paths []string
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s", r.Method)
		}
		paths = append(paths, r.URL.Path)
		var command model.ApplicationCommand
		if err := json.NewDecoder(r.Body).Decode(&command); err != nil {
			t.Error(err)
		}
		if command.Name != "ping" || len(command.Options) != 1 {
			t.Errorf("command = %+v", command)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"id":"1","name":"ping"}`))
	}))
	defer server.Close()
	client, err := rest.New(rest.Config{BaseURL: server.URL, Token: "test-token", HTTP: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	b := &Bot{REST: client, ApplicationID: "app"}
	boom := errors.New("handler error")
	calls := 0
	handler := func(context.Context, model.Interaction) error { calls++; return boom }
	option := model.CommandOption{Type: model.OptionTypeString, Name: "text", Description: "Text"}
	if err := b.Slash("ping", "Ping", handler, option); err != nil {
		t.Fatal(err)
	}
	if err := b.Slash("ping", "Duplicate", handler); err == nil {
		t.Fatal("duplicate accepted")
	}
	if err := b.Slash("bad name", "Invalid", handler); err == nil {
		t.Fatal("invalid name accepted")
	}
	if err := b.Slash("nil", "Invalid", nil); err == nil {
		t.Fatal("nil handler accepted")
	}
	if err := b.RegisterGuildSlashCommands(context.Background(), ""); err == nil {
		t.Fatal("empty guild accepted")
	}
	if err := b.RegisterGuildSlashCommands(context.Background(), "guild"); err != nil {
		t.Fatal(err)
	}
	if err := b.RegisterGlobalSlashCommands(context.Background()); err != nil {
		t.Fatal(err)
	}
	if len(paths) != 2 || paths[0] != "/v1/applications/app/guilds/guild/commands" || paths[1] != "/v1/applications/app/commands" {
		t.Fatalf("paths = %v", paths)
	}
	mux := events.NewMux()
	mux.On(gateway.EventInteractionCreate, events.Listen(b.HandleSlash))
	for _, tc := range []struct {
		payload string
		want    bool
	}{
		{`{"type":2,"data":{"name":"ping"}}`, true},
		{`{"type":4,"data":{"name":"ping"}}`, false},
		{`{"type":2,"data":{"name":"other"}}`, false},
	} {
		err := mux.Handle(context.Background(), gateway.Event{Name: gateway.EventInteractionCreate, Data: []byte(tc.payload)})
		if errors.Is(err, boom) != tc.want {
			t.Errorf("payload %s: %v", tc.payload, err)
		}
	}
	if calls != 1 {
		t.Fatalf("calls = %d", calls)
	}
}

func TestSetSlashCommandsBatch(t *testing.T) {
	calls := 0
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls++
		if r.Method != http.MethodPut {
			t.Errorf("method = %s", r.Method)
		}
		var commands []model.ApplicationCommand
		if err := json.NewDecoder(r.Body).Decode(&commands); err != nil {
			t.Error(err)
		}
		if len(commands) != 2 || commands[0].Name != "ping" || commands[1].Name != "echo" {
			t.Errorf("commands = %+v", commands)
		}
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()
	client, err := rest.New(rest.Config{BaseURL: server.URL, Token: "test-token", HTTP: server.Client()})
	if err != nil {
		t.Fatal(err)
	}
	b := &Bot{REST: client, ApplicationID: "app"}
	ctx := context.Background()
	if err := b.SetGlobalSlashCommands(ctx); err == nil {
		t.Fatal("empty list accepted")
	}
	handler := func(context.Context, model.Interaction) error { return nil }
	for _, name := range []string{"ping", "echo"} {
		if err := b.Slash(name, "Description", handler); err != nil {
			t.Fatal(err)
		}
	}
	if err := b.SetGuildSlashCommands(ctx, ""); err == nil {
		t.Fatal("empty guild accepted")
	}
	if err := b.SetGuildSlashCommands(ctx, "guild"); err != nil {
		t.Fatal(err)
	}
	if err := b.SetGlobalSlashCommands(ctx); err != nil {
		t.Fatal(err)
	}
	if calls != 2 {
		t.Fatalf("calls = %d", calls)
	}
}
