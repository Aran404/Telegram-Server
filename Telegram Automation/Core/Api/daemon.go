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
			emptyStruct := types.CreateSlotBson{}

			types.DumpNewSlotInstance(&emptyStruct)

			err = h.DeleteSlot(i.PID)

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

		   // Can cause issues if the function unexpectedly closes.
		   // This behaviour should not occur though.
		   return
		}
	}
}

func (h *Handler) UpdateDatabaseLogistics() {
	instances, err := h.GetAllSlots()

	if err != nil {
		logger.LogPanic(err.Error())
	}

	// Create a new goroutine handler for each instance.
	for _, in := range instances {
		go func(in *types.CreateSlotBson) {
			c := make(chan *types.SlotLogistics)

			go CreateJsonMonitor(c, in.PathToBatch)

			for {
				logistics := <-c // Continuously listen for updates on the channel.

				// The information could have changed, so we get the database row again.
				in, err := h.GetSlotByPID(in.PID)

				if err != nil {
					logger.LogError(err.Error())
					return
				}

				// Update the database row with the logistics information.
				in.Iterations = logistics.Iterations
				in.MessageFails = logistics.MessageFails
				in.MessagesSent = logistics.MessagesSent

				err = h.EditSlotBson(in)

				if err != nil {
					logger.LogError(err.Error())
					return
				}
			}
		}(in)
	}
}

func StartThreads() {
	go H.DeleteInvalidInstances()
	go H.HandleAllValidInstances()
	go H.UpdateDatabaseLogistics()
}
