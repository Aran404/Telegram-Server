package api

import (
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"strings"
)

const (
	ForwardMessageEndpoint = "http://localhost:5920/forward-message"
)

// CheckStock checks the amount of batches that are available and in use.
func CheckBatches() (batches *types.GetBatchesPayload, err error) {
	var JsonBatches []types.SlotJson

	fileInfo, err = ioutil.ReadDir("./Slots")

	if err != nil {
		LogMessages[int, string](types.Fatal, fmt.Sprintf("Could not check batches. Error: %v", err.Error()))
		utils.LogPanic("Could not check batches. Error: %v", err.Error())
		return
	}

	for _, file := range fileInfo {
		var Batch types.SlotJson

		filePath := fmt.Sprintf("%v/slot.json", file.Name())

		data, err := os.Open(filePath)

		if err != nil {
			LogMessages[int, string](types.Fatal, fmt.Sprintf("Could not open file: %v. Error: %v", filePath, err.Error()))
			continue
		}

		if err := json.NewDecoder(data).Decode(&Batch); err != nil {
			LogMessages[int, string](types.Fatal, fmt.Sprintf("Could not decode json: %v. Error: %v", filePath, err.Error()))
			continue
		}

		Batch.Path = strings.ReplaceAll(filePath, "/slot.json", "")
		JsonBatches = append(JsonBatches, Batch)
	}

	for _, v := range JsonBatches {
		if v.PID == "" {
			batches.Available++
		} else {
			batches.Unavailable++
		}
	}

	batches.Slots = JsonBatches

	return
}

func CheckInStock(subscriptionType ...int) (bool, string) {
	filter := func(n int) bool {
		if len(subscriptionType) == 0 {
			return true
		}

		return n == subscriptionType[0]
	}

	batches, err := CheckBatches()

	if err != nil {
		utils.LogError(err.Error())
		return false, ""
	}

	if batches.Available == 0 {
		return false, ""
	}

	for _, slot := range batches.Slots {
		if filter(slot.SubscriptionType) {
			return true, slot.Path
		}
	}

	return false, ""
}

// Will return when the slot runs out.
func ForwardMessagesTask(PID string) {

}
