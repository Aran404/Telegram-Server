package test

import (
	api "Telegram/Core/Api"
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"bytes"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"github.com/charmbracelet/log"
)

var Client = http.DefaultClient

func testCreateUserNoAuth() {
	r, err := Client.Post("http://localhost:8100/api/create-user", "application/json", strings.NewReader(`{"PID": "Test123"}`))

	if err != nil {
		log.Error(err.Error())
		return
	}

	if r.StatusCode == 401 {
		log.Info("Passed Test 1 ✅")
	} else {
		log.Error("Did Not Pass Test 1 ❌")
	}
}

func testCreateUser() {
	req, _ := http.NewRequest("POST", "http://localhost:8100/api/create-user", strings.NewReader(`{"PID": "Test123"}`))
	req.Header.Add("authorization", api.AdministratorApiKey)
	r, err := Client.Do(req)

	if err != nil {
		log.Error(err.Error())
		return
	}

	if r.StatusCode == 204 {
		log.Info("Passed Test 2 ✅")
	} else {
		log.Error("Did Not Pass Test 2 ❌")
	}
}

func testCheckSlot() {
	req, _ := http.NewRequest("POST", "http://localhost:8100/api/check-slot", strings.NewReader(`{"PID": "Test1234"}`))
	r, err := Client.Do(req)

	if err != nil {
		log.Error(err.Error())
		return
	}

	if r.StatusCode != 200 {
		log.Info("Passed Test 3 ✅")
	} else {
		log.Error("Did Not Pass Test 3 ❌")
	}
}

func testCreateSlot() {
	payload, _ := json.Marshal(types.CreateSlotPayload{
		PID:              "Test123",
		ChannelLink:      "Test",
		SubscriptionType: 3,
		Delay:            100,
		Duration:         uint64(time.Now().Unix() + int64(2630000)),
	})

	req, _ := http.NewRequest("POST", "http://localhost:8100/api/create-slot", bytes.NewBuffer(payload))
	req.Header.Add("authorization", api.AdministratorApiKey)
	r, err := Client.Do(req)

	if err != nil {
		log.Error(err.Error())
		return
	}

	if r.StatusCode == 204 {
		log.Info("Passed Test 4 ✅")
	} else {
		log.Error("Did Not Pass Test 4 ❌")
	}
}

func checkslot() {
	req, _ := http.NewRequest("POST", "http://localhost:8100/api/check-slot", strings.NewReader(`{"PID": "Test123"}`))
	r, err := Client.Do(req)

	if err != nil {
		log.Error(err.Error())
		return
	}

	if r.StatusCode == 200 {
		log.Info("Passed Test 5 ✅")
	} else {
		log.Error("Did Not Pass Test 5 ❌")
	}
}

func deleteslot() {
	req, _ := http.NewRequest("POST", "http://localhost:8100/api/delete-slot", strings.NewReader(`{"PID": "Test123"}`))
	req.Header.Add("authorization", api.AdministratorApiKey)
	r, err := Client.Do(req)

	if err != nil {
		log.Error(err.Error())
		return
	}

	if r.StatusCode == 204 {
		log.Info("Passed Test 7 ✅")
	} else {
		log.Error("Did Not Pass Test 7 ❌")
	}
}

func checkslots() {
	req, _ := http.NewRequest("GET", "http://localhost:8100/api/check-slots", nil)
	r, err := Client.Do(req)

	if err != nil {
		log.Error(err.Error())
		return
	}

	if r.StatusCode == 200 {
		log.Info("Passed Test 6 ✅")
	} else {
		log.Error("Did Not Pass Test 6 ❌")
	}
}

func Test() {
	utils.Clear()
	api.GatherAllEndpoints()
	go api.Serve(8100)

	log.Info("Serving API", "Port", 8100)
	log.Info("Connected To Database")

	testCreateUserNoAuth()
	testCreateUser()
	testCheckSlot()
	testCreateSlot()
	checkslot()
	checkslots()
	deleteslot()
	if api.H.AuthenticateUser("Test123") != nil {
		log.Info("Passed Test 8 ✅")
	} else {
		log.Error("Did Not Pass Test 8 ❌")
	}
}
