package micup

import (
	"github.com/yestefir/micup.go/v2/internal/model"
)

const (
	ChannelTypeGuildText          = model.ChannelTypeGuildText
	ChannelTypeDM                 = model.ChannelTypeDM
	ChannelTypeGuildVoice         = model.ChannelTypeGuildVoice
	ChannelTypeGroupDM            = model.ChannelTypeGroupDM
	ChannelTypeGuildCategory      = model.ChannelTypeGuildCategory
	ChannelTypeGuildAnnouncement  = model.ChannelTypeGuildAnnouncement
	ChannelTypeAnnouncementThread = model.ChannelTypeAnnouncementThread
	ChannelTypePublicThread       = model.ChannelTypePublicThread
	ChannelTypePrivateThread      = model.ChannelTypePrivateThread
	ChannelTypeGuildForum         = model.ChannelTypeGuildForum
	ChannelTypeGuildMedia         = model.ChannelTypeGuildMedia
	ChannelTypeGuildLink          = model.ChannelTypeGuildLink
	ChannelTypePersonalNotes      = model.ChannelTypePersonalNotes
)

type (
	User               = model.User
	Guild              = model.Guild
	Invite             = model.Invite
	RoleColors         = model.RoleColors
	Channel            = model.Channel
	Message            = model.Message
	MessageOptions     = model.MessageOptions
	MessageEdit        = model.MessageEdit
	MessageQuery       = model.MessageQuery
	MessageReference   = model.MessageReference
	Attachment         = model.Attachment
	UploadedAttachment = model.UploadedAttachment
	AllowedMentions    = model.AllowedMentions
	Emoji              = model.Emoji
	Reaction           = model.Reaction
	Member             = model.Member
	Pin                = model.Pin
	PinsPage           = model.PinsPage
	PinQuery           = model.PinQuery
	Embed              = model.Embed
	EmbedFooter        = model.EmbedFooter
	EmbedMedia         = model.EmbedMedia
	EmbedAuthor        = model.EmbedAuthor
	EmbedField         = model.EmbedField
	Interaction        = model.Interaction
	InteractionGuild   = model.InteractionGuild
	Modal              = model.Modal
	TextInput          = model.TextInput
	ModalData          = model.ModalData
	ApplicationCommand = model.ApplicationCommand
	CommandOption      = model.CommandOption
	CommandChoice      = model.CommandChoice
	Catalog            = model.Catalog
	Messages           = model.Messages
	CommandData        = model.CommandData
	CommandDataOption  = model.CommandDataOption
	Resolved           = model.Resolved
	ComponentData      = model.ComponentData
	ActionRow          = model.ActionRow
	Button             = model.Button
	SelectMenu         = model.SelectMenu
	SelectOption       = model.SelectOption
	SelectDefault      = model.SelectDefault
	VoiceState         = model.VoiceState
	VoiceServerUpdate  = model.VoiceServerUpdate
)

const (
	MessageTypeDefault              = model.MessageTypeDefault
	MessageTypeRecipientAdd         = model.MessageTypeRecipientAdd
	MessageTypeRecipientRemove      = model.MessageTypeRecipientRemove
	MessageTypeCall                 = model.MessageTypeCall
	MessageTypeChannelNameChange    = model.MessageTypeChannelNameChange
	MessageTypeChannelIconChange    = model.MessageTypeChannelIconChange
	MessageTypeChannelPinnedMessage = model.MessageTypeChannelPinnedMessage
	MessageTypeUserJoin             = model.MessageTypeUserJoin
	MessageTypeChannelFollowAdd     = model.MessageTypeChannelFollowAdd
	MessageTypeThreadCreated        = model.MessageTypeThreadCreated
	MessageTypeReply                = model.MessageTypeReply
	MessageTypeThreadStarterMessage = model.MessageTypeThreadStarterMessage
)

const (
	MessageFlagCrossposted           = model.MessageFlagCrossposted
	MessageFlagIsCrosspost           = model.MessageFlagIsCrosspost
	MessageFlagSuppressEmbeds        = model.MessageFlagSuppressEmbeds
	MessageFlagSourceMessageDeleted  = model.MessageFlagSourceMessageDeleted
	MessageFlagHasThread             = model.MessageFlagHasThread
	MessageFlagEphemeral             = model.MessageFlagEphemeral
	MessageFlagSuppressNotifications = model.MessageFlagSuppressNotifications
	MessageFlagVoiceMessage          = model.MessageFlagVoiceMessage
)

const (
	MaxEmbeds          = model.MaxEmbeds
	MaxAttachments     = model.MaxAttachments
	MaxBulkDelete      = model.MaxBulkDelete
	MaxMessagesPerPage = model.MaxMessagesPerPage
	MentionUsers       = model.MentionUsers
	MentionRoles       = model.MentionRoles
	MentionEveryone    = model.MentionEveryone
)

const (
	ComponentTypeActionRow = model.ComponentTypeActionRow
	ComponentTypeButton    = model.ComponentTypeButton
	ButtonStylePrimary     = model.ButtonStylePrimary
	ButtonStyleSecondary   = model.ButtonStyleSecondary
	ButtonStyleSuccess     = model.ButtonStyleSuccess
	ButtonStyleDanger      = model.ButtonStyleDanger
	ButtonStyleLink        = model.ButtonStyleLink
	MaxActionRows          = model.MaxActionRows
	MaxButtonsPerRow       = model.MaxButtonsPerRow
	MaxCustomIDLength      = model.MaxCustomIDLength
	MaxButtonLabelLength   = model.MaxButtonLabelLength
)

const (
	ComponentTypeStringSelect      = model.ComponentTypeStringSelect
	ComponentTypeUserSelect        = model.ComponentTypeUserSelect
	ComponentTypeRoleSelect        = model.ComponentTypeRoleSelect
	ComponentTypeMentionableSelect = model.ComponentTypeMentionableSelect
	ComponentTypeChannelSelect     = model.ComponentTypeChannelSelect
	SelectDefaultUser              = model.SelectDefaultUser
	SelectDefaultRole              = model.SelectDefaultRole
	SelectDefaultChannel           = model.SelectDefaultChannel
	MaxSelectOptions               = model.MaxSelectOptions
	MaxSelectPlaceholder           = model.MaxSelectPlaceholder
	MaxSelectOptionLabel           = model.MaxSelectOptionLabel
	MaxSelectOptionValue           = model.MaxSelectOptionValue
	MaxSelectOptionDescription     = model.MaxSelectOptionDescription
)

const (
	InteractionTypePing               = model.InteractionTypePing
	InteractionTypeApplicationCommand = model.InteractionTypeApplicationCommand
	InteractionTypeMessageComponent   = model.InteractionTypeMessageComponent
	InteractionTypeAutocomplete       = model.InteractionTypeAutocomplete
	InteractionTypeModalSubmit        = model.InteractionTypeModalSubmit
	InteractionContextGuild           = model.InteractionContextGuild
	InteractionContextBotDM           = model.InteractionContextBotDM
	InteractionContextPrivateChannel  = model.InteractionContextPrivateChannel
	CommandTypeChatInput              = model.CommandTypeChatInput
	CommandTypeUser                   = model.CommandTypeUser
	CommandTypeMessage                = model.CommandTypeMessage
	OptionTypeSubcommand              = model.OptionTypeSubcommand
	OptionTypeSubcommandGroup         = model.OptionTypeSubcommandGroup
	OptionTypeString                  = model.OptionTypeString
	OptionTypeInteger                 = model.OptionTypeInteger
	OptionTypeBoolean                 = model.OptionTypeBoolean
	OptionTypeUser                    = model.OptionTypeUser
	OptionTypeChannel                 = model.OptionTypeChannel
	OptionTypeRole                    = model.OptionTypeRole
	OptionTypeMentionable             = model.OptionTypeMentionable
	OptionTypeNumber                  = model.OptionTypeNumber
	OptionTypeAttachment              = model.OptionTypeAttachment
	MaxCommandOptions                 = model.MaxCommandOptions
	MaxCommandChoices                 = model.MaxCommandChoices
	MaxCommandName                    = model.MaxCommandName
	MaxCommandDescription             = model.MaxCommandDescription
	ComponentTypeTextInput            = model.ComponentTypeTextInput
	TextInputStyleShort               = model.TextInputStyleShort
	TextInputStyleParagraph           = model.TextInputStyleParagraph
	MaxModalInputs                    = model.MaxModalInputs
	MaxModalTitle                     = model.MaxModalTitle
	MaxTextInputLabel                 = model.MaxTextInputLabel
	MaxTextInputLength                = model.MaxTextInputLength
)

func NewActionRow(buttons ...Button) ActionRow { return model.NewActionRow(buttons...) }

func PrimaryButton(customID, label string) Button { return model.PrimaryButton(customID, label) }

func SecondaryButton(customID, label string) Button { return model.SecondaryButton(customID, label) }

func SuccessButton(customID, label string) Button { return model.SuccessButton(customID, label) }

func DangerButton(customID, label string) Button { return model.DangerButton(customID, label) }

func LinkButton(url, label string) Button { return model.LinkButton(url, label) }

func DisableButtons(rows []ActionRow) []ActionRow { return model.DisableButtons(rows) }

func DisableComponents(rows []ActionRow) []ActionRow { return model.DisableComponents(rows) }

func NewSelectRow(menu SelectMenu) ActionRow { return model.NewSelectRow(menu) }

func StringSelect(customID string, options ...SelectOption) SelectMenu {
	return model.StringSelect(customID, options...)
}

func UserSelect(customID string) SelectMenu { return model.UserSelect(customID) }

func RoleSelect(customID string) SelectMenu { return model.RoleSelect(customID) }

func MentionableSelect(customID string) SelectMenu { return model.MentionableSelect(customID) }

func ChannelSelect(customID string, channelTypes ...int) SelectMenu {
	return model.ChannelSelect(customID, channelTypes...)
}

func NewSelectOption(label, value string) SelectOption { return model.NewSelectOption(label, value) }

func DefaultUser(id string) SelectDefault { return model.DefaultUser(id) }

func DefaultRole(id string) SelectDefault { return model.DefaultRole(id) }

func DefaultChannel(id string) SelectDefault { return model.DefaultChannel(id) }

func ShortInput(customID, label string) TextInput { return model.ShortInput(customID, label) }

func ParagraphInput(customID, label string) TextInput { return model.ParagraphInput(customID, label) }
