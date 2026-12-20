# Migrating to v1.5.0

The module path remains `github.com/yestefir/micup.go`. The previously public `src/...` packages are no longer available; use the root `micup` package or `github.com/yestefir/micup.go/voice` instead. Install with `go get github.com/yestefir/micup.go@v1.5.0`.

The v2.0.0 release is superseded by v1.5.0. If you adopted it, change imports from `github.com/yestefir/micup.go/v2` and `github.com/yestefir/micup.go/v2/voice` back to the paths above. Its tag remains available for existing users.

The following historical notes describe the v0.3 to v0.4 migration.

# Migrating from v0.3 to v0.4

The import path stays `github.com/yestefir/micup.go` and most names are unchanged. Internally the code moved into domain packages under `internal/`; applications keep importing the root package and `github.com/yestefir/micup.go/voice`.

| v0.3 | v0.4 |
|---|---|
| `*micup.Client` | `*micup.Bot` |
| `client.BotID` | `b.ID` |
| `client.GatewayEndpoint()` | `b.Endpoints().Gateway` |
| `client.REST(ctx, method, path, body, dest)` | `b.REST.Do(ctx, method, path, body, dest)` |
| `client.SendMessage`, `SendMessageWithOptions`, `Channel` | `b.REST.SendMessage`, `b.REST.SendMessageWithOptions`, `b.REST.Channel` |
| `client.RespondToInteraction`, `DeferInteraction`, `SendInteractionFollowup` | same names on `b.REST` |
| `client.NewSession(options)` returns `*Session` | `b.NewSession(options)` returns `(*Session, error)` |
| `client.NewShardManager(micup.ShardManagerOptions{...})` | `b.NewShardManager(micup.ShardOptions{...})` |
| `micup.State.Apply(event)` | `micup.State.Apply(event.Name, event.Data)` |
| `micup.Interaction.Member`, `User` as raw JSON | `*micup.Member`, `*micup.User` |

Unchanged: `micup.New`, `micup.Config`, `micup.DefaultOrigin`, `micup.Session`, `micup.SessionOptions`, `micup.VoiceJoin`, `micup.Event`, `micup.EventHandler`, every `micup.Event*` and `micup.Op*` constant, `micup.CloseError`, every `micup.Err*` error, `micup.ShardForGuild`, `micup.ShardManager`, `micup.DefaultIdentifyInterval`, `micup.APIError`, all payload types (`micup.MessageCreate`, `micup.MessageOptions`, `micup.Embed`, ...), and the `voice` package.

New: `micup.NewREST`, `micup.RunGateway`, `micup.NewSession`, `micup.NewShardManager` and `micup.NewState` for building parts without `micup.New`, plus `b.SessionConfig()` and `b.Endpoints()`, and [buttons](components.md).
