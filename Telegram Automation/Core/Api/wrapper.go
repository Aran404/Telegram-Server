package api

import (
	types "Telegram/Core/Types"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"time"

	logger "Telegram/Core/Log"

	"github.com/google/go-cmp/cmp"
)

const (
	ForwardMessageEndpoint = "http://localhost:5920/forward-message"
)

var (
	Subscriptions *types.Subscriptions
	Processing    []string
)

// CheckBatches checks the amount of batches that are available and in use.
func CheckBatches() (batches *types.GetBatchesPayload, err error) {
	var JsonBatches []types.SlotJson

	fileInfo, err := os.ReadDir("./Slots")

	if err != nil {
		logger.LogPanic("Could not check batches. Error: %v", err.Error())
		return
	}

	for _, file := range fileInfo {
		var Batch types.SlotJson

		if !file.IsDir() {
			continue
		}

		filePath := fmt.Sprintf("%v/slot.json", file.Name())

		data, err := os.Open(filePath)

		if err != nil {
			logger.LogError("Could not open file: %v. Error: %v", filePath, err.Error())
			continue
		}

		if err := json.NewDecoder(data).Decode(&Batch); err != nil {
			logger.LogError("Could not open file: %v. Error: %v", filePath, err.Error())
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
		logger.LogError("Could not get batches. Error: %v", err.Error())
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

func CreateJsonMonitor(c chan *types.SlotLogistics, path string) {
	path = strings.ReplaceAll(path, "slot.json", "stats.json")

	var Response *types.SlotLogistics
	types.LoadJson(path, Response)

	for {
		var Check *types.SlotLogistics
		types.LoadJson(path, Response)

		// Stats.json has changed
		if !cmp.Equal(Check, Response) {
			Response = Check
			c <- Response
		}

		time.Sleep(types.JsonMonitorDelay)
	}
}

// ForwardMessagesTask Will return when the slot runs out or if an error occurs. Errors are seen as non fatal in this instance.
func ForwardMessagesTask(slot *types.CreateSlotBson) {
	forwardMessage := func() {
		client := http.DefaultClient

		// Set No Timeout
		client.Timeout = 0

		data := map[string]interface{}{
			"PID":  slot.PID,
			"Path": slot.PathToBatch,
		}

		payload, err := json.Marshal(data)

		if err != nil {
			logger.LogError("Could not marshal payload, PID: %v. Error: %v", slot.PID, err.Error())
			return
		}

		response, err := client.Post(ForwardMessageEndpoint, "application/json", bytes.NewBuffer(payload))

		if err != nil {
			logger.LogError("Could not POST ForwardMessage, PID: %v. Error: %v", slot.PID, err.Error())
			return
		}

		if response.StatusCode != 200 {
			body := func(r *http.Response) string {
				b, _ := io.ReadAll(r.Body)

				return string(b)
			}(response)

			logger.LogError("Could not POST ForwardMessage, PID: %v. Status Code: %v, Body: %v", slot.PID, response.StatusCode, body)
			return
		}
	}

	delay := func() time.Duration {
		for _, v := range Subscriptions.Subs {
			if v.SubscriptionType == int(slot.SubscriptionType) {
				return time.Duration(v.Delay) * time.Second
			}
		}

		logger.LogError("Could not get delay. PID: %v, Subscription Type: %v", slot.PID, slot.SubscriptionType)
		return time.Duration(0)
	}()

	if delay == time.Duration(0) {
		return
	}

	Processing = append(Processing, slot.PID)

	for {
		_, err := H.GetSlotByPID(slot.PID)

		if err != nil {
			if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
				return
			}

			logger.LogError("Could not get slot, PID: %v. Error: %v", slot.PID, err.Error())
			return
		}

		forwardMessage()

		time.Sleep(delay)
	}
}
