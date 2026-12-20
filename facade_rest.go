package micup

import (
	"github.com/yestefir/micup.go/v2/internal/bot"
	"github.com/yestefir/micup.go/v2/internal/rest"
)

type (
	RESTClient        = rest.Client
	RESTConfig        = rest.Config
	APIError          = rest.APIError
	FieldError        = rest.FieldError
	Application       = rest.Application
	PublicApplication = rest.PublicApplication
	InviteOptions     = bot.InviteOptions
	RequestOption     = rest.RequestOption
	File              = rest.File
	Upload            = rest.Upload
)

func EmojiString(emoji Emoji) string { return rest.EmojiString(emoji) }

const (
	CodeInvalidFormBody       = rest.CodeInvalidFormBody
	CodeRateLimited           = rest.CodeRateLimited
	CodeNewDMRateLimited      = rest.CodeNewDMRateLimited
	CodeSlowmodeRateLimited   = rest.CodeSlowmodeRateLimited
	CodeResourceLocked        = rest.CodeResourceLocked
	CodeUnauthorized          = rest.CodeUnauthorized
	CodeMissingAccess         = rest.CodeMissingAccess
	CodeMissingPermissions    = rest.CodeMissingPermissions
	CodeTwoFactorRequired     = rest.CodeTwoFactorRequired
	CodeCommunicationDisabled = rest.CodeCommunicationDisabled
	CodeContentBlocked        = rest.CodeContentBlocked
	CodeSpamBlocked           = rest.CodeSpamBlocked
	CodeCannotSendEmpty       = rest.CodeCannotSendEmpty
	CodeUnknownChannel        = rest.CodeUnknownChannel
	CodeUnknownGuild          = rest.CodeUnknownGuild
	CodeUnknownMember         = rest.CodeUnknownMember
	CodeUnknownMessage        = rest.CodeUnknownMessage
	CodeUnknownRole           = rest.CodeUnknownRole
	CodeUnknownUser           = rest.CodeUnknownUser
	CodeUnknownInvite         = rest.CodeUnknownInvite
	CodeUnknownEmoji          = rest.CodeUnknownEmoji
	CodeUnknownSticker        = rest.CodeUnknownSticker
	CodeUnknownWebhook        = rest.CodeUnknownWebhook
	CodeThreadArchived        = rest.CodeThreadArchived
	CodeThreadLocked          = rest.CodeThreadLocked
	CodeMaxActiveThreads      = rest.CodeMaxActiveThreads
	CodeNSFWAgeRestricted     = rest.CodeNSFWAgeRestricted
	CodeFeatureDisabled       = rest.CodeFeatureDisabled
)

func ErrorCode(err error) string { return rest.ErrorCode(err) }

func IsErrorCode(err error, codes ...string) bool { return rest.IsErrorCode(err, codes...) }

func IsNotFound(err error) bool { return rest.IsNotFound(err) }

func IsForbidden(err error) bool { return rest.IsForbidden(err) }

func NewREST(config RESTConfig) (*RESTClient, error) { return rest.New(config) }

func TokenID(token string) (string, bool) { return rest.TokenID(token) }

func WithReason(reason string) RequestOption { return rest.WithReason(reason) }
