# micup.go

[![Go Reference](https://pkg.go.dev/badge/github.com/yestefir/micup.go/v2.svg)](https://pkg.go.dev/github.com/yestefir/micup.go/v2)
[![CI](https://github.com/yestefir/micup.go/actions/workflows/ci.yml/badge.svg)](https://github.com/yestefir/micup.go/actions/workflows/ci.yml)

`micup.go` is a standalone Go client for Micup bots, following the Fluxer API that Micup runs on. It covers:

- **Gateway:** sessions that resume, replay unprocessed events and re-identify on the same socket; a shard manager for many shards in one process; optional zstd-stream compression; ignored events and presence; command pacing below Micup's limits.
- **Gateway commands:** member requests, guild and channel member counts, Lazy Request subscriptions and voice state updates; every Micup dispatch event, including threads, calls, emojis, stickers and member lists, has a typed payload.
- **State:** guilds with settings, emojis and stickers, channels and threads with permission overwrites, roles, member roles and voice states, with permission and role hierarchy checks.
- **REST:** messages (send, edit, forward, crosspost, delete, bulk delete, list, search), buttons, select menus, modals and commands, reactions, pins, typing, DMs, files (multipart and presigned uploads), channels, threads and forums, roles, guild settings, members, invites, emojis, stickers, audit logs, bans, moderation and webhooks, with paging iterators, Micup's error codes and rate limit rules.
- **Localization:** command name and description translations, a message catalog that answers in the interaction's locale, and validation of the localized texts, for verified bots.
- **Routing:** an interaction router for commands, autocomplete, components and modals, next to the typed event mux, and optional `slog` logging.
- **Helpers:** mentions, timestamps, markdown escaping, an embed builder, media URLs, snowflake times and permission names.
- **Voice:** the join handshake with fast refusal and permission checks, grant rotation, Opus publishing to LiveKit, and a player with FFmpeg sources, pause, skip and volume.

The module keeps platform transport separate from application behavior. It does not implement music search, queues, command syntax, persistence, or worker coordination.

## Used in production

[mitune.net](https://mitune.net), one of the largest music bots on Micup, runs on micup.go.

## Requirements

- Go 1.26.8 or newer
- A Micup bot token
- FFmpeg with `libopus` enabled when publishing voice audio

## Install

```sh
go get github.com/yestefir/micup.go/v2@v2.0.0
```

## Quick start

```go
import micup "github.com/yestefir/micup.go/v2"

b, err := micup.New(ctx, micup.Config{Token: os.Getenv("MICUP_BOT_TOKEN")})
if err != nil {
	log.Fatal(err)
}

mux := micup.NewEventMux()
mux.On(micup.EventMessageCreate, micup.Listen(func(ctx context.Context, message micup.MessageCreate) error {
	if message.Author.Bot || message.Content != "!ping" {
		return nil
	}
	_, err := b.REST.SendMessage(ctx, message.ChannelID, "pong", message.ID)
	return err
}))

s, err := b.NewSession(micup.SessionOptions{Handler: micup.Safe(mux.Handle, micup.SafeOptions{})})
if err != nil {
	log.Fatal(err)
}
err = s.Run(ctx)
```

Every event has a typed payload; see [Events and typed payloads](docs/events.md). Slash and context menu commands are registered over REST; see [Commands](docs/commands.md).

Channels, roles, threads, invites, emojis and search are described in [Channels, roles, threads and invites](docs/channels.md), and mentions, embeds and media URLs in [Formatting](docs/formatting.md).

Bots in many guilds use `b.NewShardManager(micup.ShardOptions{ShardCount: 4, Session: options})` instead of `b.NewSession`. See [Shards](docs/gateway.md#shard-manager).

## Public API

For a complete program with token validation and Ctrl+C shutdown, see the [runnable ping bot](examples/README.md).

Applications import only two paths:

| Import | Contains |
|---|---|
| `github.com/yestefir/micup.go/v2` | Everything: bot setup, REST, Gateway events, sessions, shards, state cache, payload types, errors |
| `github.com/yestefir/micup.go/v2/voice` | LiveKit room and PCM→Opus publishing (separate so bots without voice skip LiveKit and WebRTC) |

Both are thin facades over `internal/`. Code under `internal/` can be moved or split without changing these import paths or names; a test fails if a facade gains logic of its own.

See [the guides](docs/README.md) for setup, Gateway events, voice publishing, security boundaries, and the [v0.3 → v0.4 migration](docs/migration.md).

## Repository layout

The implementation lives under `internal/`, one package per domain:

```text
facade_*.go    Public facade: package micup, grouped by API area
events.go      Public facade: event names, payload types, event mux
voice/         Public facade: package voice
internal/
  bot/         Entry point: discovery, bot identity, wiring for sessions and shards
  discovery/   /.well-known endpoint discovery and origin checks
  rest/        Authenticated REST client: channels, messages, interactions, users
  gateway/     Opcodes, close codes, event names, single-connection Gateway loop
  events/      Payload type per Gateway event, registry, typed decoding, event mux
  state/       Guild channel and voice state cache
  session/     Reconnecting, resuming session for one shard; voice join handshake
  shard/       Guild-to-shard mapping and multi-shard Manager
  model/       Domain types shared by REST and Gateway
  voice/       LiveKit room and PCM-to-Opus publishing
  anonymize/   Captured payload anonymizer
  fixture/     Shared Gateway test fixture
  httpx/       Redirect-safe HTTP client
  layers/      Package dependency and facade rules
  version/     Library version
docs/          User, API, architecture, and contributor guides
```

Package dependencies point one way and are enforced by a test; see [Architecture](docs/architecture.md). Go source files intentionally contain no comments, apart from the package documentation in each `doc.go`.

Run `make check` before sending a change. CI runs the same checks on Linux, macOS and Windows.

## License

This project is free to use under the [MIT License](LICENSE), including in commercial projects. Keep the copyright and license notice with copies or substantial portions of the software.

The current release is `v2.0.0`. Release history is in [CHANGELOG.md](CHANGELOG.md).

`SessionOptions.TrackMembers` / `Session.MemberInventories()`: [maintained member inventories](docs/guilds.md#maintained-member-inventories).
