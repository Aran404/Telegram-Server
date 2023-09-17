package api

import (
	types "Telegram/Core/Types"
	"time"
)

func (h *Handler) CheckSlot(pid string) (*types.SlotInformation, error) {
	slot, err := h.GetSlotByPID(pid)

	if err != nil {
		return nil, err
	}

	slotInfo := &types.SlotInformation{
		Groups:       slot.Groups,
		Accounts:     slot.Accounts,
		MessagesSent: slot.MessagesSent,
		Iterations:   slot.Iterations,
		MessageFails: slot.MessageFails,
		Duration:     slot.Duration,
		TimeLeft:     int(int64(slot.Duration) - time.Now().Unix()),
		Subscription: slot.Subscription,
		ChannelLink:  slot.ChannelLink,
	}

	return slotInfo, err
}

func (h *Handler) CheckSlots() ([]*types.SlotInformation, error) {
	var AllSlots []*types.SlotInformation

	slots, err := h.GetAllSlots()

	if err != nil {
		return nil, err
	}

	for _, slot := range slots {
		slotInfo := &types.SlotInformation{
			Groups:       slot.Groups,
			Accounts:     slot.Accounts,
			MessagesSent: slot.MessagesSent,
			Iterations:   slot.Iterations,
			MessageFails: slot.MessageFails,
			Duration:     slot.Duration,
			TimeLeft:     int(int64(slot.Duration) - time.Now().Unix()),
			Subscription: slot.Subscription,
			ChannelLink:  slot.ChannelLink,
		}

		AllSlots = append(AllSlots, slotInfo)
	}

	return AllSlots, nil
}

func (h *Handler) UpdateSlot(pid string, channelLink string) error {
	slot, err := h.GetSlotByPID(pid)

	if err != nil {
		return err
	}

	payload := &types.CreateSlotPayload{
		PID:         pid,
		ChannelLink: channelLink,
		Duration:    uint64(slot.Duration),
	}

	err = h.EditSlot(payload)

	if err != nil {
		return err
	}

	return nil
}
