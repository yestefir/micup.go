# Slash echo bot

A complete guild-scoped slash command using only the public `micup` package: register `/echo`, decode a typed interaction, and send an ephemeral response visible to the invoking user.

## Run

Use Go 1.26.8 or newer, invite a test bot with application-command access to a test guild, and copy that guild's ID. Run from the repository root. This uses the checked-out library, including APIs not yet in a tagged release. No message-content grant or FFmpeg is needed.

PowerShell:

```powershell
$env:MICUP_BOT_TOKEN = '<your test bot token>'
$env:MICUP_GUILD_ID = '<your test guild ID>'
go run ./examples/slash-echo
```

Bash:

```sh
export MICUP_BOT_TOKEN='<your test bot token>'
export MICUP_GUILD_ID='<your test guild ID>'
go run ./examples/slash-echo
```

The example reads the environment directly, without loading `.env` files. Missing configuration stops startup before network access. Keep tokens out of source code and commits.

Use `/echo text:hello` in the configured guild; expect a private `hello` response. Text is limited to 1,000 characters by the command definition. Whitespace-only input receives a helpful response. Other commands, autocomplete events, and interactions from other guilds are ignored. The library disables mention parsing by default.

## Registration and lifecycle

Use a dedicated test bot and guild: starting this program creates or updates the guild command named `echo`. `RegisterGuildSlashCommands` creates or updates defined commands individually and leaves differently named commands in place. The registration persists after Ctrl+C; remove the `echo` command with `DeleteGuildCommand` when you no longer need it. The example deliberately leaves it registered between runs.

`b.Slash` defines the command, its handler, and its typed option together. `b.HandleSlash`, attached to the event mux, routes command interactions to that handler; the handler checks the guild ID because routing itself is not guild-scoped.

For a bot that owns the **entire** command list in several guilds, replace the single-guild registration call with:

```go
err := b.SetGuildsSlashCommands(ctx, guildIDs, micup.GuildSlashSyncOptions{
    Concurrency: 2,
    MaxRetries:  3,
})
if err != nil {
    return err
}
```

Define `guildIDs` as the list of target guild IDs. This sends one bulk request per guild with bounded concurrency and retries 429 responses using `RetryAfter`. It replaces each guild's complete command list, removing commands not defined with `b.Slash` or `b.SlashCommand`; successful guild updates are not rolled back if another fails. `SetGuildSlashCommands` provides the same replacement behavior for one guild. See [command registration](../../docs/commands.md#simple-slash-commands) for details.

Ctrl+C cancels the session and closes the Gateway connection. Guild commands should be available immediately; if `/echo` is missing, check the guild ID and application-command access, and make sure the bot has reached Gateway readiness. The startup log announces that connection is starting, not that it is already ready.

The handler responds directly without background work. Micup requires the first response or deferral within 3 seconds. For slower operations, defer first and then edit the response; see [answering commands](../../docs/commands.md#answering).
