package api

import (
	types "Telegram/Core/Types"
	"errors"
	"time"
)

var IsAuthorized = func(err error) bool {
	return errors.Is(err, types.Unauthorized)
}

// We assume Admin is authorized.
func (h *Handler) CreateNewUser(PID string) (string, error) {
	// PID := FormatUUID(uuid.NewString())

	err := h.DumpStruct(&types.CreateSlotPayload{
		PID: PID,
	})

	if err != nil {
		return "", err
	}

	return PID, nil
}

func (h *Handler) AuthenticateUser(pid string) error {
	_, err := h.GetSlotByPID(pid)

	if err != nil {
		if errors.Is(err, types.NoUser) {
			return types.Unauthorized
		}

		return err
	}

	return nil
}

func (h *Handler) DeleteSlot(pid string) error {
	if err := h.AuthenticateUser(pid); err != nil {
		return err
	}

	err := h.DeleteUserByPID(pid)

	if err != nil {
		return err
	}

	return nil
}

func (h *Handler) ExtendSlot(pid string, duration time.Duration) error {
	if err := h.AuthenticateUser(pid); err != nil {
		return err
	}

	slot, err := h.CheckSlot(pid)

	if err != nil {
		return err
	}

	payload := &types.CreateSlotPayload{
		PID:      pid,
		Duration: uint64(duration.Seconds() + float64(int64(slot.Duration)-time.Now().Unix())),
	}

	err = h.EditSlot(payload)

	if err != nil {
		return err
	}

	return nil
}
