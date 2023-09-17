package types

import "time"

type SlotInformation struct {
	Groups       int
	Accounts     int
	MessagesSent int
	Iterations   int
	MessageFails int
	Duration     int
	TimeLeft     int
	Subscription int
	ChannelLink  string
}

type CreateSlotPayload struct {
	PID              string  `json:"PID"`
	ChannelLink      string  `json:"ChannelLink"`
	SubscriptionType float64 `json:"SubscriptionType"`
	Delay            uint64  `json:"Delay"`
	Duration         uint64  `json:"Duration"`
}

type CreateSlotBson struct {
	PID              string  `bson:"PID"`
	ChannelLink      string  `bson:"ChannelLink"`
	SubscriptionType float64 `bson:"SubscriptionType"`
	Delay            int     `bson:"Delay"`
	Groups           int     `bson:"Groups"`
	Accounts         int     `bson:"Accounts"`
	MessagesSent     int     `bson:"MessagesSent"`
	Iterations       int     `bson:"Iterations"`
	MessageFails     int     `bson:"MessageFails"`
	Duration         int     `bson:"Duration"`
	Subscription     int     `bson:"Subscription"`
}

type DeleteSlotPayload struct {
	PID string `json:"PID"`
}

type ExtendSlotPayload struct {
	PID      string `json:"PID"`
	Duration uint64 `json:"Duration"`
}

type CheckSlotPayload struct {
	PID string `json:"PID"`
}

type CreateUserPayload struct {
	PID string `json:"PID"`
}

type CheckSlotsPayload struct {
	PID         string `json:"PID"`
	ChannelLink string `json:"ChannelLink"`
}

type UpdateSlotPayload struct {
	PID         string `json:"PID"`
	ChannelLink string `json:"ChannelLink"`
}

func UintToTime(t uint64) time.Duration {
	return time.Second * time.Duration(t)
}

func NewSlotInstance(p *CreateSlotPayload) *CreateSlotBson {
	return &CreateSlotBson{
		PID:              p.PID,
		ChannelLink:      p.ChannelLink,
		SubscriptionType: p.SubscriptionType,
		Delay:            int(p.Delay),
		Duration:         int(p.Duration),
	}
}
