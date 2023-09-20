package api

import (
	logger "Telegram/Core/Log"
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"time"

	"github.com/google/go-cmp/cmp"
)

// DeleteInvalidInstances is a no return function. Panics may occur.
func (h *Handler) DeleteInvalidInstances() {
	validInstance := func(d int64) bool {
		return (time.Now().Unix() - d) <= 0
	}

	instances, err := h.GetAllSlots()

	if err != nil {
		logger.LogPanic(err.Error())
	}

	for _, i := range instances {
		if !validInstance(int64(i.Duration)) {
			err := h.DeleteSlot(i.PID)

			if err != nil {
				logger.LogError("Could not delete slot. Error: %v", err.Error())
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
		logger.LogPanic(err.Error())
	}

	for _, in := range instances {
		if !utils.ArrayContains(Processing, in.PID) {
			go ForwardMessagesTask(in)
		}
	}

	for {
		check, err := h.GetAllSlots()

		if err != nil {
			logger.LogPanic(err.Error())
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
