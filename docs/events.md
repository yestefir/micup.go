# Events and typed payloads

Every Gateway dispatch arrives as a `micup.Event` with a `Name` and raw JSON `Data`. micup.go knows a payload type for each event in the table below. Names it does not know are still delivered unchanged, so new Micup events reach the handler before the module learns them.

## Reading a payload

`micup.EventAs[T]` decodes an event into its payload type. It returns an error when `T` is not the type registered for that event name, so a handler cannot silently read a `MESSAGE_CREATE` as a `MessageDelete`.

```go
switch event.Name {
case micup.EventMessageDelete:
	deleted, err := micup.EventAs[micup.MessageDelete](event)
	if err != nil {
		return err
	}
	log.Printf("message %s deleted in %s", deleted.ID, deleted.ChannelID)
}
```

`micup.DecodeEvent(event)` returns the payload as `any` for a type switch. For an unknown name it returns the raw `json.RawMessage` and no error.

`micup.KnownEvents()` lists every event name the module defines, grouped by domain.

## Event mux

`micup.NewEventMux()` routes events to typed listeners. `mux.Handle` is a `micup.EventHandler`, so it plugs into `SessionOptions.Handler`, `ShardOptions.Handler` or `b.Gateway`.

```go
mux := micup.NewEventMux()
mux.On(micup.EventMessageCreate, micup.Listen(func(ctx context.Context, m micup.MessageCreate) error {
	if m.Author.Bot || m.Content != "!ping" {
		return nil
	}
	_, err := b.REST.SendMessage(ctx, m.ChannelID, "pong", m.ID)
	return err
}))
mux.On(micup.EventGuildRoleCreate, micup.Listen(func(ctx context.Context, e micup.RoleEvent) error {
	log.Printf("role %s created in %s", e.Role.Name, e.GuildID)
	return nil
}))
mux.HandleRaw("SOMETHING_NEW", func(ctx context.Context, event micup.Event) error { return nil })
mux.HandleAll(func(ctx context.Context, event micup.Event) error { return nil })

s, err := b.NewSession(micup.SessionOptions{Handler: mux.Handle})
```

| Method | Behavior |
|---|---|
| `On(name, micup.Listen(fn))` | Calls `fn` with the decoded payload. Panics at registration when `fn`'s parameter type is not the payload type of `name` |
| `HandleRaw(name, handler)` | Calls a plain `EventHandler` for one name, including names without a payload type |
| `HandleAll(handler)` | Calls `handler` for every event, after the named handlers |
| `Handle(ctx, event)` | Runs every matching handler in registration order and returns their errors joined |

Handlers for one event run in order on the session's goroutine; a slow handler delays the next event.

## Errors, panics and timeouts

A handler error closes the connection and the event is replayed after the reconnect (see [the Gateway guide](gateway.md#session)). A permanent failure, such as a `403` when the bot cannot write to a channel, would reconnect forever, and a panic in a handler stops the whole process. `micup.Safe` wraps an `EventHandler` against both:

```go
handler := micup.Safe(mux.Handle, micup.SafeOptions{
	Timeout: 30 * time.Second,
	Logger:  slog.Default(),
	Retry:   func(err error) bool { return errors.Is(err, errDatabaseDown) },
})
s, err := b.NewSession(micup.SessionOptions{Handler: handler})
```

| Field | Behavior |
|---|---|
| `Timeout` | Cancels the context passed to the handler after this long. The handler must honor its context; `Safe` cannot stop code that ignores it. Zero means no limit |
| `Logger` | Receives handler errors and panics, with the event name and, for panics, the stack. Defaults to `slog.Default()` |
| `Retry` | Reports which errors are worth a reconnect and replay. Every other error is logged and swallowed. Nil retries nothing |

A panic is logged and swallowed. When the session's own context has ended, `Safe` returns the handler's error unchanged so the event stays unacknowledged. `Safe` does not run handlers concurrently; events still arrive in order, so a slow handler delays the next event.

### Long work in the background

Keep long work such as a music search off the handler. `micup.Go` runs it in its own goroutine with the same protection as `Safe`: a panic is logged and swallowed, an error is logged, and `Timeout` cancels its context.

```go
mux.On(micup.EventInteractionCreate, micup.Listen(func(ctx context.Context, i micup.Interaction) error {
	micup.Go(appCtx, micup.GoOptions{Name: "search", Timeout: time.Minute}, func(ctx context.Context) error {
		results, err := search(ctx, query)
		if err != nil {
			return err
		}
		return respond(ctx, i, results)
	})
	return nil
}))
```

Pass your application's context, not the handler's, so the task survives a Gateway reconnect and stops when the application shuts down; a context that ends silences the error log. `Go` returns a channel that closes when the task ends, which lets you wait for running tasks before exiting. The handler returns at once, so Micup treats the event as processed and does not replay it if the task fails; report failures to the user from inside the task. Interactions need an initial response within Micup's deadline, so defer first (`DeferInteraction`) before long work.

## Guild tags

A user can show the tag of one guild next to their name. Micup sends this as `tag_guild_id` on the user object (`micup.User.TagGuildID`, `nil` when no tag is shown). A guild's own tag text and badge are `micup.Guild.GuildTag` and `GuildTagBadge`, delivered with `GUILD_CREATE` and `GUILD_UPDATE`. Micup has no dedicated guild tag event: a changed tag arrives inside `GUILD_MEMBER_UPDATE` (any member) or `USER_UPDATE` (the bot itself).

`mux.OnGuildTagChange` turns those updates into changes:

```go
mux := micup.NewEventMux()
mux.OnGuildTagChange(func(ctx context.Context, change micup.GuildTagChange) error {
	if change.Cleared() {
		log.Printf("%s removed their tag (was %s)", change.UserID, change.Previous)
		return nil
	}
	log.Printf("%s now shows the tag of guild %s", change.UserID, change.Current)
	return nil
})
```

| Field | Meaning |
|---|---|
| `UserID` | The user whose tag changed |
| `GuildID` | The guild of the member event; empty for `USER_UPDATE` |
| `Previous` | The tag guild last seen for the user, empty when none was seen |
| `Current` | The tag guild now shown, empty when the tag was cleared |

Each registration keeps its own record of the last tag seen per user, and calls the handler only when `Current` differs from `Previous`. `GUILD_MEMBERS_CHUNK` fills that record without calling the handler, so a member request does not look like many changes. Micup sends a tag change as two identical `GUILD_MEMBER_UPDATE` events; the handler runs once for them. `TagGuildID` is the ID of the guild whose tag is shown. A user first seen with a tag already set reports `Previous` as empty. The record lives in memory and starts empty on each process start.

## Payload types

The table is generated from the registry. Captured means the payload type is tested against an anonymized payload recorded from Micup.

<!-- events:start -->
| Event | Constant | Payload | Captured |
|---|---|---|---|
| `READY` | `micup.EventReady` | `micup.Ready` | yes |
| `RESUMED` | `micup.EventResumed` | `micup.Resumed` | yes |
| `RATE_LIMITED` | `micup.EventRateLimited` | `micup.RateLimited` | no |
| `SESSIONS_REPLACE` | `micup.EventSessionsReplace` | `micup.SessionsReplace` | yes |
| `GATEWAY_ROLLOUT_UPDATE` | `micup.EventGatewayRolloutUpdate` | `micup.GatewayRollout` | yes |
| `GUILD_CREATE` | `micup.EventGuildCreate` | `micup.GuildCreate` | yes |
| `GUILD_SYNC` | `micup.EventGuildSync` | `micup.GuildCreate` | no |
| `GUILD_UPDATE` | `micup.EventGuildUpdate` | `micup.GuildUpdate` | yes |
| `GUILD_DELETE` | `micup.EventGuildDelete` | `micup.GuildDelete` | no |
| `GUILD_AUDIT_LOG_ENTRY_CREATE` | `micup.EventGuildAuditLogEntryCreate` | `micup.AuditLogEntryCreate` | yes |
| `GUILD_ROLE_CREATE` | `micup.EventGuildRoleCreate` | `micup.RoleEvent` | yes |
| `GUILD_ROLE_UPDATE` | `micup.EventGuildRoleUpdate` | `micup.RoleEvent` | yes |
| `GUILD_ROLE_UPDATE_BULK` | `micup.EventGuildRoleUpdateBulk` | `micup.RoleUpdateBulk` | yes |
| `GUILD_ROLE_DELETE` | `micup.EventGuildRoleDelete` | `micup.RoleDelete` | yes |
| `GUILD_MEMBER_ADD` | `micup.EventGuildMemberAdd` | `micup.GuildMember` | no |
| `GUILD_MEMBER_UPDATE` | `micup.EventGuildMemberUpdate` | `micup.GuildMember` | yes |
| `GUILD_MEMBER_REMOVE` | `micup.EventGuildMemberRemove` | `micup.GuildMemberRemove` | no |
| `GUILD_MEMBERS_CHUNK` | `micup.EventGuildMembersChunk` | `micup.MembersChunk` | yes |
| `GUILD_BAN_ADD` | `micup.EventGuildBanAdd` | `micup.GuildBan` | no |
| `GUILD_BAN_REMOVE` | `micup.EventGuildBanRemove` | `micup.GuildBan` | no |
| `CHANNEL_CREATE` | `micup.EventChannelCreate` | `micup.Channel` | yes |
| `CHANNEL_UPDATE` | `micup.EventChannelUpdate` | `micup.Channel` | yes |
| `CHANNEL_UPDATE_BULK` | `micup.EventChannelUpdateBulk` | `micup.ChannelUpdateBulk` | yes |
| `CHANNEL_DELETE` | `micup.EventChannelDelete` | `micup.Channel` | yes |
| `CHANNEL_PINS_UPDATE` | `micup.EventChannelPinsUpdate` | `micup.ChannelPinsUpdate` | yes |
| `MESSAGE_CREATE` | `micup.EventMessageCreate` | `micup.MessageCreate` | yes |
| `MESSAGE_UPDATE` | `micup.EventMessageUpdate` | `micup.MessageCreate` | yes |
| `MESSAGE_DELETE` | `micup.EventMessageDelete` | `micup.MessageDelete` | yes |
| `MESSAGE_DELETE_BULK` | `micup.EventMessageDeleteBulk` | `micup.MessageDeleteBulk` | yes |
| `MESSAGE_REACTION_ADD` | `micup.EventReactionAdd` | `micup.ReactionEvent` | yes |
| `MESSAGE_REACTION_REMOVE` | `micup.EventReactionRemove` | `micup.ReactionEvent` | yes |
| `MESSAGE_REACTION_REMOVE_ALL` | `micup.EventReactionRemoveAll` | `micup.ReactionRemoveAll` | yes |
| `MESSAGE_REACTION_REMOVE_EMOJI` | `micup.EventReactionRemoveEmoji` | `micup.ReactionRemoveEmoji` | yes |
| `USER_UPDATE` | `micup.EventUserUpdate` | `micup.User` | yes |
| `PRESENCE_UPDATE` | `micup.EventPresenceUpdate` | `micup.PresenceUpdate` | no |
| `TYPING_START` | `micup.EventTypingStart` | `micup.TypingStart` | yes |
| `INVITE_CREATE` | `micup.EventInviteCreate` | `micup.Invite` | yes |
| `INVITE_DELETE` | `micup.EventInviteDelete` | `micup.InviteDelete` | yes |
| `WEBHOOKS_UPDATE` | `micup.EventWebhooksUpdate` | `micup.WebhooksUpdate` | yes |
| `INTERACTION_CREATE` | `micup.EventInteractionCreate` | `micup.Interaction` | yes |
| `APPLICATION_COMMANDS_UPDATE` | `micup.EventApplicationCommandsUpdate` | `micup.ApplicationCommandsUpdate` | yes |
| `VOICE_STATE_UPDATE` | `micup.EventVoiceStateUpdate` | `micup.VoiceState` | yes |
| `VOICE_SERVER_UPDATE` | `micup.EventVoiceServerUpdate` | `micup.VoiceServerUpdate` | yes |
| `GUILD_EMOJIS_UPDATE` | `micup.EventGuildEmojisUpdate` | `micup.GuildEmojisUpdate` | yes |
| `GUILD_STICKERS_UPDATE` | `micup.EventGuildStickersUpdate` | `micup.GuildStickersUpdate` | yes |
| `GUILD_MEMBER_LIST_UPDATE` | `micup.EventGuildMemberListUpdate` | `micup.MemberListUpdate` | no |
| `GUILD_COUNTS_UPDATE` | `micup.EventGuildCountsUpdate` | `micup.GuildCountsUpdate` | no |
| `CHANNEL_RECIPIENT_ADD` | `micup.EventChannelRecipientAdd` | `micup.ChannelRecipient` | no |
| `CHANNEL_RECIPIENT_REMOVE` | `micup.EventChannelRecipientRemove` | `micup.ChannelRecipient` | no |
| `CHANNEL_MEMBER_COUNTS_UPDATE` | `micup.EventChannelMemberCountsUpdate` | `micup.ChannelMemberCountsUpdate` | no |
| `PRESENCE_UPDATE_BULK` | `micup.EventPresenceUpdateBulk` | `micup.PresenceUpdateBulk` | no |
| `PASSIVE_UPDATES` | `micup.EventPassiveUpdates` | `micup.PassiveUpdates` | no |
| `MESSAGE_REACTION_ADD_MANY` | `micup.EventReactionAddMany` | `micup.ReactionAddMany` | no |
| `THREAD_CREATE` | `micup.EventThreadCreate` | `micup.ThreadCreate` | yes |
| `THREAD_UPDATE` | `micup.EventThreadUpdate` | `micup.Channel` | yes |
| `THREAD_DELETE` | `micup.EventThreadDelete` | `micup.ThreadDelete` | yes |
| `THREAD_LIST_SYNC` | `micup.EventThreadListSync` | `micup.ThreadListSync` | yes |
| `THREAD_MEMBER_UPDATE` | `micup.EventThreadMemberUpdate` | `micup.ThreadMember` | yes |
| `THREAD_MEMBERS_UPDATE` | `micup.EventThreadMembersUpdate` | `micup.ThreadMembersUpdate` | no |
| `THREAD_MEMBER_LIST_UPDATE` | `micup.EventThreadMemberListUpdate` | `micup.ThreadMemberListUpdate` | no |
| `CALL_CREATE` | `micup.EventCallCreate` | `micup.Call` | no |
| `CALL_UPDATE` | `micup.EventCallUpdate` | `micup.Call` | no |
| `CALL_DELETE` | `micup.EventCallDelete` | `micup.CallDelete` | no |
| `ENTRANCE_SOUND_PLAY` | `micup.EventEntranceSoundPlay` | `micup.EntranceSoundPlay` | no |
| `RELATIONSHIP_ADD` | `micup.EventRelationshipAdd` | `micup.Relationship` | no |
| `RELATIONSHIP_UPDATE` | `micup.EventRelationshipUpdate` | `micup.Relationship` | no |
| `RELATIONSHIP_REMOVE` | `micup.EventRelationshipRemove` | `micup.RelationshipRemove` | no |
<!-- events:end -->

## How payloads are kept accurate

Payload types live in `internal/events`, one file per domain (`guild.go`, `member.go`, `message.go`, …). `registry.go` maps each event name to its type. Tests enforce that:

- every name in `gateway.KnownEvents()` has a registered type, and every registered name is known;
- every event has an anonymized payload in `internal/events/testdata` or is listed as uncaptured in `events_test.go`;
- every captured payload decodes without error, and key fields are checked per event;
- this page lists every event with its current type.

The session cache and member inventories decode with the same types through `events.Parse`, which keeps the fields it could read when Micup sends a value of an unexpected type, so one changed field does not drop an event.

To add an event: add the name to `internal/gateway/names.go` and `knownEvents`, add the payload type to the right file in `internal/events`, register it in `registry.go`, add an alias to the root `events.go`, add a captured payload to `internal/events/testdata` (see [Captured Micup payloads](contributing.md#captured-micup-payloads)), then run `go test -run 'TestPublicAPIIsStable|TestEventDocsAreCurrent' -update-api -update-docs .`.
