package types

import (
	utils "Telegram/Core/Utils"
	"encoding/json"
	"os"
	"time"
)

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

type SlotLogistics struct {
	MessagesSent int
	Iterations   int
	MessageFails int
}

type CreateSlotPayload struct {
	PID              string  `json:"PID"`
	ChannelLink      string  `json:"ChannelLink"`
	SubscriptionType float64 `json:"SubscriptionType"`
	Duration         uint64  `json:"Duration"`
	PathToBatch      string  `json:"PathToBatch"`
}

type CreateSlotBson struct {
	PID              string  `bson:"PID"`
	ChannelLink      string  `bson:"ChannelLink"`
	SubscriptionType float64 `bson:"SubscriptionType"`
	Groups           int     `bson:"Groups"`
	Accounts         int     `bson:"Accounts"`
	MessagesSent     int     `bson:"MessagesSent"`
	Iterations       int     `bson:"Iterations"`
	MessageFails     int     `bson:"MessageFails"`
	Duration         int     `bson:"Duration"`
	PathToBatch      string  `bson:"PathToBatch"`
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

type SlotJson struct {
	PID              string `json:"PID"`
	SubscriptionType int    `json:"SubscriptionType"`
	Path             string `json:"path"`
}

type GetBatchesPayload struct {
	Available   int        `json:"Available"`
	Unavailable int        `json:"Unavailable"`
	Slots       []SlotJson `json:"Slots"`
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

func DumpNewSlotInstance(s *CreateSlotBson) {
	file, err := os.Create(s.PathToBatch)

	if err != nil {
		utils.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", s.PathToBatch, s.PID, err.Error())
		return
	}

	defer file.Close()

	jsonData, err := json.MarshalIndent(s, "", "  ")

	if err != nil {
		utils.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", s.PathToBatch, s.PID, err.Error())
		return
	}

	_, err = file.Write(jsonData)

	if err != nil {
		utils.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", s.PathToBatch, s.PID, err.Error())
		return
	}
}
