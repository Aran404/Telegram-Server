package main

import (
	api "Telegram/Core/Api"
	logger "Telegram/Core/Log"
	types "Telegram/Core/Types"
	utils "Telegram/Core/Utils"
	"time"
)

var (
	Config *types.Config
)

func init() {
// set json monitor
	utils.Clear()
	types.LoadJson("Data/Config.json", Config)
	utils.SetTitle("Telegram | Developed by Aran | Host: http://localhost:%d", Config.Port)
}

func runServer() {
	api.NewHandler(Config.Port)

	<-time.After(time.Second * 10)

	logger.LogInfo("Endpoints are hosted. Port: %v", Config.Port)
}

func main() {
	runServer()

	select {}
}
