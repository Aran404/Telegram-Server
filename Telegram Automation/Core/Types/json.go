package types

import (
	logger "Telegram/Core/Log"

	"encoding/json"
	"os"
	"strings"

	utils "Telegram/Core/Utils"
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

type DumpNewSlotStruct struct {
	*CreateSlotBson
	Proxies []map[string]string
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
	slot.CreateSlotBson = s

	slot.Proxies = func() (m []map[string]string) {
		path := strings.ReplaceAll(slot.PathToBatch, "slot.json", "Configs")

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

	file, err := os.Create(slot.PathToBatch)

	if err != nil {
		logger.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", slot.PathToBatch, slot.PID, err.Error())
		return
	}

	defer file.Close()

	jsonData, err := json.MarshalIndent(slot, "", "  ")

	if err != nil {
		logger.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", slot.PathToBatch, slot.PID, err.Error())
		return
	}

	_, err = file.Write(jsonData)

	if err != nil {
		logger.LogError("Could not dump new slot instance. Path: %v, PID: %v, Error: %v", slot.PathToBatch, slot.PID, err.Error())
		return
	}
}
