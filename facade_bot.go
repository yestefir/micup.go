package micup

import (
	"context"

	"github.com/yestefir/micup.go/v2/internal/bot"
	"github.com/yestefir/micup.go/v2/internal/discovery"
)

const Version = bot.Version

type (
	Config                = bot.Config
	Bot                   = bot.Bot
	GuildSlashSyncOptions = bot.GuildSlashSyncOptions
)

func New(ctx context.Context, config Config) (*Bot, error) { return bot.New(ctx, config) }

const DefaultOrigin = discovery.DefaultOrigin

type Endpoints = discovery.Endpoints

const MaxGuildsPerShard = bot.MaxGuildsPerShard
