package micup

import (
	"context"

	"github.com/yestefir/micup.go/v2/internal/gateway"
)

type (
	Event          = gateway.Event
	EventHandler   = gateway.Handler
	GatewayOptions = gateway.Options
	GatewayConn    = gateway.Conn
	Resume         = gateway.Resume
	CloseError     = gateway.CloseError
	GatewayError   = gateway.GatewayError
)

func RunGateway(ctx context.Context, options GatewayOptions, handler EventHandler) error {
	return gateway.Run(ctx, options, handler)
}

const (
	VoiceChannelFull        = gateway.VoiceChannelFull
	VoiceP2PConsentRequired = gateway.VoiceP2PConsentRequired
	VoiceP2PUnavailable     = gateway.VoiceP2PUnavailable
)

const (
	OpDispatch                   = gateway.OpDispatch
	OpHeartbeat                  = gateway.OpHeartbeat
	OpIdentify                   = gateway.OpIdentify
	OpPresenceUpdate             = gateway.OpPresenceUpdate
	OpVoiceStateUpdate           = gateway.OpVoiceStateUpdate
	OpRequestGuildMembers        = gateway.OpRequestGuildMembers
	OpGatewayError               = gateway.OpGatewayError
	OpLazyRequest                = gateway.OpLazyRequest
	OpRequestGuildCounts         = gateway.OpRequestGuildCounts
	OpRequestChannelMemberCounts = gateway.OpRequestChannelMemberCounts
	OpResume                     = gateway.OpResume
	OpReconnect                  = gateway.OpReconnect
	OpInvalidSession             = gateway.OpInvalidSession
	OpHello                      = gateway.OpHello
	OpHeartbeatAck               = gateway.OpHeartbeatAck
	OpVoiceSignal                = gateway.OpVoiceSignal
	OpRequestForumUnreads        = gateway.OpRequestForumUnreads
)

const (
	CloseUnknownError         = gateway.CloseUnknownError
	CloseUnknownOpcode        = gateway.CloseUnknownOpcode
	CloseDecodeError          = gateway.CloseDecodeError
	CloseNotAuthenticated     = gateway.CloseNotAuthenticated
	CloseAuthenticationFailed = gateway.CloseAuthenticationFailed
	CloseAlreadyAuthenticated = gateway.CloseAlreadyAuthenticated
	CloseInvalidSequence      = gateway.CloseInvalidSequence
	CloseRateLimited          = gateway.CloseRateLimited
	CloseSessionTimeout       = gateway.CloseSessionTimeout
	CloseInvalidShard         = gateway.CloseInvalidShard
	CloseShardingRequired     = gateway.CloseShardingRequired
	CloseInvalidAPIVersion    = gateway.CloseInvalidAPIVersion
)

func ValidateSubscriptions(subscriptions map[string]Subscription) error {
	return gateway.ValidateSubscriptions(subscriptions)
}

var (
	ErrReconnectRequested = gateway.ErrReconnectRequested
	ErrGatewayClosed      = gateway.ErrClosed
)

const (
	FlagDebounceMessageReactions = gateway.FlagDebounceMessageReactions
	FlagChannelThreads           = gateway.FlagChannelThreads
	FlagGuildVisits              = gateway.FlagGuildVisits
)
