package api

import (
	database "Telegram/Core/Database"
	logger "Telegram/Core/Log"
	types "Telegram/Core/Types"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

var (
	H *Handler
)

/* All following functions wrap the *Handler methods all functions */

// FIX: Make it read the slot.json instead of the database.
func CheckSlotWrap(w http.ResponseWriter, r *http.Request) {
	var (
		Payload  *types.CheckSlotPayload
		Response []byte
	)

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if Payload.PID == "" {
		http.Error(w, "No PID Provided.", http.StatusBadRequest)
		return
	}

	slot, err := H.CheckSlot(Payload.PID)

	if err != nil {
		if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	Response, err = json.Marshal(slot)

	if err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(Response)

	if err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func CheckSlotsWrap(w http.ResponseWriter, r *http.Request) {
	var (
		Response []byte
	)

	if r.Method != http.MethodGet {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	slot, err := H.CheckSlots()

	if err != nil {
		if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	Response, err = json.Marshal(slot)

	if err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	_, err = w.Write(Response)

	if err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
}

func UpdateSlotWrap(w http.ResponseWriter, r *http.Request) {
	var (
		Payload *types.UpdateSlotPayload
	)

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if Payload.PID == "" {
		http.Error(w, "No PID Provided.", http.StatusBadRequest)
		return
	}

	err := H.UpdateSlot(Payload.PID, Payload.ChannelLink)

	if err != nil {
		if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// CreateNewUserWrap Adds PID to database. Does not create a valid instance.
func CreateNewUserWrap(w http.ResponseWriter, r *http.Request) {
	var (
		Payload *types.CreateUserPayload
	)

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if r.Header.Get("authorization") != AdministratorApiKey {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}

	if Payload.PID == "" {
		http.Error(w, "No PID Provided.", http.StatusBadRequest)
		return
	}

	err := H.DumpStruct(&types.CreateSlotPayload{PID: Payload.PID})

	if err != nil {
		if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func CreateNewSlotWrap(w http.ResponseWriter, r *http.Request) {
	var (
		Payload *types.CreateSlotPayload
	)

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if r.Header.Get("authorization") != AdministratorApiKey {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}

	if Payload.PID == "" {
		http.Error(w, "No PID Provided.", http.StatusBadRequest)
		return
	}

	inStock, path := CheckInStock(int(Payload.SubscriptionType))

	if !inStock {
		logger.LogError("No Stock. PID: %v", Payload.PID)
		http.Error(w, "No Slots in stock.", http.StatusBadRequest)
		return
	}

	err := H.EditSlot(&types.CreateSlotPayload{
		PID:              Payload.PID,
		ChannelLink:      Payload.ChannelLink,
		SubscriptionType: Payload.SubscriptionType,
		Duration:         Payload.Duration,
		PathToBatch:      path,
	})

	if err != nil {
		if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	slot, err := H.GetSlotByPID(Payload.PID)

	if err != nil {
		logger.LogError(fmt.Sprintf("Could not setup slot.json, PID: %v. Error: %v", slot.PID, err.Error()))
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	/*
		1. Slot is in the Database.
		2. /Slots/./slot.json is filled with the slot's information.
		3. /Slots/./slot.json is filled with reset statistics.
	*/

	types.DumpNewSlotInstance(slot)

	w.WriteHeader(http.StatusNoContent)
}

func DeleteSlotWrap(w http.ResponseWriter, r *http.Request) {
	var (
		Payload *types.DeleteSlotPayload
	)

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		logger.LogError(err.Error())
		return
	}

	if r.Header.Get("authorization") != AdministratorApiKey {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}

	if Payload.PID == "" {
		http.Error(w, "No PID Provided.", http.StatusBadRequest)
		return
	}

	err := H.DeleteSlot(Payload.PID)

	if err != nil {
		if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func ExtendSlotWrap(w http.ResponseWriter, r *http.Request) {
	var (
		Payload *types.ExtendSlotPayload
	)

	if r.Method != http.MethodPost {
		http.Error(w, "Method Not Allowed", http.StatusMethodNotAllowed)
		return
	}

	if err := json.NewDecoder(r.Body).Decode(&Payload); err != nil {
		logger.LogError(err.Error())
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if r.Header.Get("authorization") != AdministratorApiKey {
		http.Error(w, "401 Unauthorized", http.StatusUnauthorized)
		return
	}

	if Payload.PID == "" {
		http.Error(w, "No PID Provided.", http.StatusBadRequest)
		return
	}

	err := H.ExtendSlot(Payload.PID, time.Duration(Payload.Duration*uint64(time.Second)))

	if err != nil {
		if errors.Is(err, types.NoUser) || errors.Is(err, types.Unauthorized) {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		logger.LogError(err.Error())

		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusNoContent)
}

func GatherAllEndpoints() {
	Database := database.NewDatabase(database.DatabaseName)

	H.Database = Database

	http.HandleFunc("/api/check-slot", CheckSlotWrap)
	http.HandleFunc("/api/check-slots", CheckSlotsWrap)
	http.HandleFunc("/api/update-slot", UpdateSlotWrap)
	http.HandleFunc("/api/create-user", CreateNewUserWrap)
	http.HandleFunc("/api/create-slot", CreateNewSlotWrap)
	http.HandleFunc("/api/delete-slot", DeleteSlotWrap)
	http.HandleFunc("/api/extend-slot", ExtendSlotWrap)
}

func Serve(port int) {
	err := http.ListenAndServe(fmt.Sprintf(":%d", port), nil)

	if err != nil {
		logger.LogPanic(fmt.Sprintf("Could not Serve port, Error: %s", err.Error()))
	}
}

func WaitForFlaskServer(c chan bool) {
	host := `localhost:5920`

	conn, err := net.DialTimeout("tcp", host, 240*time.Second)

	if err != nil {
		if err.(net.Error).Timeout() {
			c <- false
			return
		}
	}

	defer conn.Close()

	c <- true

}

func NewHandler(port int) *Handler {
	H = &Handler{}

	// Init Subscriptions
	types.LoadJson("Data/Subscriptions.json", Subscriptions)

	// Register all the endpoints.
	GatherAllEndpoints()

	// Start Serving the port. No need to worry about error due to panic.
	go Serve(port)

	// Start instance handlers.
	go StartThreads()

	// Wait for the flask server to start.
	c := make(chan bool)

	go WaitForFlaskServer(c)

	select {
	case status := <-c:
		if !status {
			logger.LogPanic("Flask Server: 5920 did not start after 240s.")
		} else {
			break
		}
	case <-time.After(time.Second * 250):
		logger.LogPanic("Dialing taking longer than expected.")
	}

	return H
}
