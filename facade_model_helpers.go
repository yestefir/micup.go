package micup

import (
	"time"

	"github.com/yestefir/micup.go/v2/internal/model"
)

func NewCatalog(fallback string, messages Messages) (*Catalog, error) {
	return model.NewCatalog(fallback, messages)
}

type Optional[T any] = model.Optional[T]

func Set[T any](value T) Optional[T] { return model.Set(value) }

func Clear[T any]() Optional[T] { return model.Clear[T]() }

func ImageData(contentType string, data []byte) (string, error) {
	return model.ImageData(contentType, data)
}

func AttachmentURL(filename string) string { return model.AttachmentURL(filename) }

const SnowflakeEpoch = model.SnowflakeEpoch

func ParseSnowflake(id string) (uint64, error) { return model.ParseSnowflake(id) }

func SnowflakeTime(id string) (time.Time, error) { return model.SnowflakeTime(id) }

func SnowflakeAt(at time.Time) string { return model.SnowflakeAt(at) }

func CompareSnowflakes(a, b string) int { return model.CompareSnowflakes(a, b) }

func MentionUser(userID string) string { return model.MentionUser(userID) }

func MentionRole(roleID string) string { return model.MentionRole(roleID) }

func MentionChannel(channelID string) string { return model.MentionChannel(channelID) }

func FormatTimestamp(at time.Time, style string) string { return model.FormatTimestamp(at, style) }

func EscapeMarkdown(text string) string { return model.EscapeMarkdown(text) }

type (
	Presence     = model.Presence
	CustomStatus = model.CustomStatus
)

const (
	StatusOnline    = model.StatusOnline
	StatusIdle      = model.StatusIdle
	StatusDND       = model.StatusDND
	StatusInvisible = model.StatusInvisible
	StatusOffline   = model.StatusOffline

	MaxCustomStatusText  = model.MaxCustomStatusText
	MaxCustomStatusEmoji = model.MaxCustomStatusEmoji
)

func InviteURL(base, code string) (string, error) { return model.InviteURL(base, code) }

func NewEmbed() Embed { return model.NewEmbed() }

func ParsePermission(name string) (Permissions, bool) { return model.ParsePermission(name) }
