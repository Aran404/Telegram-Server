package api

import (
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"fmt"
	"github.com/charmbracelet/log"
	"github.com/google/go-cmp/cmp"
	"time"
)

// DeleteInvalidInstances is a no return function. Panics may occur.
func (h *Handler) DeleteInvalidInstances() {
	validInstance := func(d int64) bool {
		return (time.Now().Unix() - d) <= 0
	}

	instances, err := h.GetAllSlots()

	if err != nil {
		LogMessages[int, string](types.Fatal, err.Error())
		utils.LogPanic(err.Error())
	}

	for _, i := range instances {
		if !validInstance(int64(i.Duration)) {
			err := h.DeleteSlot(i.PID)

			if err != nil {
				LogMessages[int, string](types.Fatal, fmt.Sprintf("Could not delete slot. Error: %v", err.Error()))
				log.Error("Could not delete slot.", "Error", err.Error())
				continue
			}
		}

	}

	time.Sleep(types.CheckSlotsDelay)

	h.DeleteInvalidInstances()
}

func (h *Handler) HandleAllValidInstances() {
	instances, err := h.GetAllSlots()

	if err != nil {
		LogMessages[int, string](types.Fatal, err.Error())
		utils.LogPanic(err.Error())
	}

	for _, in := range instances {
		if !utils.ArrayContains(Processing, in.PID) {
			go ForwardMessagesTask(in)
		}
	}

	for {
		check, err := h.GetAllSlots()

		if err != nil {
			LogMessages[int, string](types.Fatal, err.Error())
			utils.LogPanic(err.Error())
		}

		if !cmp.Equal(check, instances) {
			h.HandleAllValidInstances()
		}
	}
}

func StartThreads() {
	go H.DeleteInvalidInstances()
	go H.HandleAllValidInstances()
}
