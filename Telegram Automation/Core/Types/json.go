package types

import (
	logger "Telegram/Core/Log"

	"encoding/json"
	"os"
	"strings"

	utils "Telegram/Core/Utils"
)

type SlotInformation struct {
	MessagesSent int
	Iterations   int
	MessageFails int
	Duration     int
	TimeLeft     int
	Subscription int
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
	PID              string  `bson:"PID" json:"PID"`
	ChannelLink      string  `bson:"ChannelLink" json:"ChannelLink"`
	SubscriptionType float64 `bson:"SubscriptionType" json:"SubscriptionType"`
	Groups           int     `bson:"Groups" json:"Groups"`
	Accounts         int     `bson:"Accounts" json:"Accounts"`
	MessagesSent     int     `bson:"MessagesSent" json:"MessagesSent"`
	Iterations       int     `bson:"Iterations" json:"Iterations"`
	MessageFails     int     `bson:"MessageFails" json:"MessageFails"`
	Duration         int     `bson:"Duration" json:"Duration"`
	PathToBatch      string  `bson:"PathToBatch" json:"PathToBatch"`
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

type DumpNewSlotStruct struct {
	Slot    *CreateSlotBson     `json:"Slot"`
	Proxies []map[string]string `json:"Proxies"`
}

func NewSlotInstance(p *CreateSlotPayload) *CreateSlotBson {
	return &CreateSlotBson{
		PID:              p.PID,
		ChannelLink:      p.ChannelLink,
		SubscriptionType: p.SubscriptionType,
		Duration:         int(p.Duration),
	}
}

func DumpNewSlotInstance(s *CreateSlotBson) {
	slot := new(DumpNewSlotStruct)
	slot.Slot = s

	slot.Proxies = func() (m []map[string]string) {
		path := strings.ReplaceAll(slot.Slot.PathToBatch, "slot.json", "Configs")

		var Configs []string
		files := utils.GetAllFiles(path)

		for _, file := range files {
			Configs = append(Configs, strings.Split(file.Name(), ".json")[0])
		}

		for _, c := range Configs {
			Proxy := utils.Readlines("Data/proxies.txt")[0]
			CProxy := strings.ReplaceAll(Proxy, "{}", utils.RandStr(8))

			m = append(m, map[string]string{
				c: CProxy,
			})
		}

		return
	}()

	file, err := os.Create(slot.Slot.PathToBatch)

	if err != nil {
		logger.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", slot.Slot.PathToBatch, slot.Slot.PID, err.Error())
		return
	}

	defer file.Close()

	jsonData, err := json.MarshalIndent(slot, "", "  ")

	if err != nil {
		logger.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", slot.Slot.PathToBatch, slot.Slot.PID, err.Error())
		return
	}

	_, err = file.Write(jsonData)

	if err != nil {
		logger.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", slot.Slot.PathToBatch, slot.Slot.PID, err.Error())
		return
	}
}
