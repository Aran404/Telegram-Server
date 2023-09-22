package types

import (
	"encoding/json"
	"os"
	"time"

	logger "Telegram/Core/Log"
)

type Config struct {
	Proxy string `json:"Proxy"`
	Port  int    `json:"Port"`
}

type Subscriptions struct {
	Subs []struct {
		SubscriptionType int `json:"subscription_type"`
		Delay            int `json:"delay"`
	}
}

func WaitForChanges(c *Config, path string) {
	for {
		LoadJson(path, c)

		time.Sleep(time.Millisecond * 100)
	}
}

func LoadJson(file string, c any) {
	jsonFile, err := os.Open(file)

	if err != nil {
		logger.LogPanic("%v", err)
	}

	defer jsonFile.Close()

	err = json.NewDecoder(jsonFile).Decode(&c)

	if err != nil {
		logger.LogPanic("%v", err)
	}
}
