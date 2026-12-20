package bot

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/yestefir/micup.go/v2/internal/model"
	"github.com/yestefir/micup.go/v2/internal/rest"
)

// GuildSlashSyncOptions controls concurrency and additional retries after the REST client's retries.
// Zero values use two workers and three additional retries. A negative MaxRetries disables additional retries.
type GuildSlashSyncOptions struct {
	Concurrency int
	MaxRetries  int
}

// SetGuildsSlashCommands replaces the complete command list in each guild.
// It returns joined errors identifying failed guilds; successful updates are not rolled back.
func (b *Bot) SetGuildsSlashCommands(ctx context.Context, guildIDs []string, options GuildSlashSyncOptions) error {
	if options.Concurrency < 0 {
		return errors.New("concurrency must not be negative")
	}
	concurrency := options.Concurrency
	if concurrency == 0 {
		concurrency = 2
	}
	retries := options.MaxRetries
	if retries == 0 {
		retries = 3
	} else if retries < 0 {
		retries = 0
	}
	seen := make(map[string]bool, len(guildIDs))
	for _, id := range guildIDs {
		if id == "" {
			return errors.New("guild ID is required")
		}
		if seen[id] {
			return fmt.Errorf("duplicate guild ID %q", id)
		}
		seen[id] = true
	}
	if len(guildIDs) == 0 {
		return ctx.Err()
	}
	b.slashMu.RLock()
	commands := make([]model.ApplicationCommand, 0, len(b.slashRoutes))
	for _, route := range b.slashRoutes {
		commands = append(commands, route.command)
	}
	b.slashMu.RUnlock()
	if len(commands) == 0 {
		return errors.New("no slash commands defined")
	}
	jobs := make(chan string)
	var wg sync.WaitGroup
	var mu sync.Mutex
	var failures []error
	for range min(concurrency, len(guildIDs)) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for id := range jobs {
				if err := b.syncGuildSlash(ctx, id, commands, retries); err != nil {
					mu.Lock()
					failures = append(failures, fmt.Errorf("guild %s: %w", id, err))
					mu.Unlock()
				}
			}
		}()
	}
dispatch:
	for _, id := range guildIDs {
		select {
		case <-ctx.Done():
			break dispatch
		case jobs <- id:
		}
	}
	close(jobs)
	wg.Wait()
	if err := ctx.Err(); err != nil {
		failures = append(failures, err)
	}
	return errors.Join(failures...)
}

func (b *Bot) syncGuildSlash(ctx context.Context, guildID string, commands []model.ApplicationCommand, retries int) error {
	for attempt := 0; ; attempt++ {
		_, err := b.REST.SetGuildCommands(ctx, b.ApplicationID, guildID, commands)
		if err == nil {
			return nil
		}
		var apiErr *rest.APIError
		if !errors.As(err, &apiErr) || apiErr.StatusCode != http.StatusTooManyRequests || attempt >= retries {
			return err
		}
		delay := apiErr.RetryAfter
		if delay <= 0 {
			delay = time.Second
		}
		timer := time.NewTimer(delay)
		select {
		case <-ctx.Done():
			if !timer.Stop() {
				select {
				case <-timer.C:
				default:
				}
			}
			return ctx.Err()
		case <-timer.C:
		}
	}
}
