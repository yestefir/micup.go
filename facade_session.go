package micup

import (
	"github.com/yestefir/micup.go/v2/internal/session"
)

type (
	Session                 = session.Session
	SessionConfig           = session.Config
	SessionOptions          = session.Options
	VoiceJoin               = session.VoiceJoin
	VoiceRefusedError       = session.VoiceRefusedError
	MembersRateLimitedError = session.MembersRateLimitedError
	ChannelLookup           = session.ChannelLookup
	MemberLookup            = session.MemberLookup
	GuildMembers            = session.GuildMembers
)

func NewSession(config SessionConfig, options SessionOptions) (*Session, error) {
	return session.New(config, options)
}

const (
	DefaultMinBackoff = session.DefaultMinBackoff
	DefaultMaxBackoff = session.DefaultMaxBackoff
)

var (
	ErrNotReady           = session.ErrNotReady
	ErrVoiceJoinPending   = session.ErrVoiceJoinPending
	ErrVoiceGrant         = session.ErrVoiceGrant
	ErrVoiceMoved         = session.ErrVoiceMoved
	ErrVoiceRefused       = session.ErrVoiceRefused
	ErrVoicePermission    = session.ErrVoicePermission
	ErrMembersRateLimited = session.ErrMembersRateLimited
	ErrNotInVoice         = session.ErrNotInVoice
	ErrNoResponse         = session.ErrNoResponse
)
