package bot

import (
	"context"
	"errors"
	"fmt"

	"github.com/yestefir/micup.go/v2/internal/model"
)

type slashRoute struct {
	command model.ApplicationCommand
	handler func(context.Context, model.Interaction) error
}

// Slash defines a slash command and its handler. Options are registered in the given order.
func (b *Bot) Slash(name, description string, handler func(context.Context, model.Interaction) error, options ...model.CommandOption) error {
	return b.SlashCommand(model.ApplicationCommand{Name: name, Description: description, Options: options}, handler)
}

// SlashCommand defines a slash command using the full command configuration.
func (b *Bot) SlashCommand(command model.ApplicationCommand, handler func(context.Context, model.Interaction) error) error {
	if handler == nil {
		return errors.New("slash command handler is required")
	}
	if command.Type != 0 && command.Type != model.CommandTypeChatInput {
		return errors.New("command must be a slash command")
	}
	if err := command.Validate(); err != nil {
		return err
	}
	b.slashMu.Lock()
	defer b.slashMu.Unlock()
	for _, route := range b.slashRoutes {
		if route.command.Name == command.Name {
			return fmt.Errorf("slash command %q already defined", command.Name)
		}
	}
	b.slashRoutes = append(b.slashRoutes, slashRoute{command: command, handler: handler})
	return nil
}

// RegisterGuildSlashCommands creates or updates defined commands without deleting other commands.
func (b *Bot) RegisterGuildSlashCommands(ctx context.Context, guildID string) error {
	if guildID == "" {
		return errors.New("guild ID is required")
	}
	return b.registerSlashCommands(ctx, guildID)
}

// RegisterGlobalSlashCommands creates or updates defined commands without deleting other commands.
func (b *Bot) RegisterGlobalSlashCommands(ctx context.Context) error {
	return b.registerSlashCommands(ctx, "")
}

func (b *Bot) registerSlashCommands(ctx context.Context, guildID string) error {
	b.slashMu.RLock()
	routes := append([]slashRoute(nil), b.slashRoutes...)
	b.slashMu.RUnlock()
	for _, route := range routes {
		var err error
		if guildID == "" {
			_, err = b.REST.CreateGlobalCommand(ctx, b.ApplicationID, route.command)
		} else {
			_, err = b.REST.CreateGuildCommand(ctx, b.ApplicationID, guildID, route.command)
		}
		if err != nil {
			return fmt.Errorf("register slash command %q: %w", route.command.Name, err)
		}
	}
	return nil
}

// HandleSlash dispatches command interactions to the handlers defined with Slash.
// Attach it to an EventMux using micup.Listen.
func (b *Bot) HandleSlash(ctx context.Context, interaction model.Interaction) error {
	if !interaction.IsCommand() {
		return nil
	}
	data, ok := interaction.CommandData()
	if !ok {
		return nil
	}
	b.slashMu.RLock()
	var handler func(context.Context, model.Interaction) error
	for _, route := range b.slashRoutes {
		if route.command.Name == data.Name {
			handler = route.handler
			break
		}
	}
	b.slashMu.RUnlock()
	if handler != nil {
		return handler(ctx, interaction)
	}
	return nil
}

// SetGuildSlashCommands replaces the guild's entire command list in one request.
// It rejects an empty list to avoid accidentally removing all commands.
func (b *Bot) SetGuildSlashCommands(ctx context.Context, guildID string) error {
	if guildID == "" {
		return errors.New("guild ID is required")
	}
	return b.setSlashCommands(ctx, guildID)
}

// SetGlobalSlashCommands replaces the global command list in one request.
// It rejects an empty list to avoid accidentally removing all commands.
func (b *Bot) SetGlobalSlashCommands(ctx context.Context) error {
	return b.setSlashCommands(ctx, "")
}

func (b *Bot) setSlashCommands(ctx context.Context, guildID string) error {
	b.slashMu.RLock()
	commands := make([]model.ApplicationCommand, 0, len(b.slashRoutes))
	for _, route := range b.slashRoutes {
		commands = append(commands, route.command)
	}
	b.slashMu.RUnlock()
	if len(commands) == 0 {
		return errors.New("no slash commands defined")
	}
	var err error
	if guildID == "" {
		_, err = b.REST.SetGlobalCommands(ctx, b.ApplicationID, commands)
	} else {
		_, err = b.REST.SetGuildCommands(ctx, b.ApplicationID, guildID, commands)
	}
	if err != nil {
		return fmt.Errorf("set slash commands: %w", err)
	}
	return nil
}
