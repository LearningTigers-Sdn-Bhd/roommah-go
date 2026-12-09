package models

type AIChannel string

const (
	AIChannelWhatsApp  AIChannel = "whatsapp"
	AIChannelInstagram AIChannel = "instagram"
	AIChannelMessenger AIChannel = "messenger"
	AIChannelTelegram  AIChannel = "telegram"
	AIChannelOther     AIChannel = "other"
)
