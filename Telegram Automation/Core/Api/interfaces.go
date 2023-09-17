package api

import (
	database "Telegram/Core/Database"
	types "Telegram/Core/Types"
	"time"
)

const (
	AdministratorApiKey = "YTUyOWYxOGE0ZGQ3ZTc4MjVkN2U1YTU1ZjNjODNjMGU0M2JlYWQ4NmUxMjQ3OGY4MmE3MGUzNGJlNmM1NWFkNzg3ZmMyZDZlOGZjNThlNTYyY2FiNTQ3MTY1NWViMWIzMGViOTI4NDliODE3ZTUxMjNjZjU1NzEwOWU3MTJmZjI="
)

type Administrator interface {
	CreateNewUser() string
	CreateNewSlot(*types.CreateSlotPayload) string
	DeleteSlot(string) error
	ExtendSlot(string, time.Duration) (uint64, error)
}

type Public interface {
	CheckSlot(string) *types.SlotInformation
	CheckSlots() []*types.SlotInformation
	UpdateSlot(string, string) error
}

type Methods interface {
	*Administrator
	*Public
}

type Handler struct {
	*database.Database
}
