package types

import (
	"encoding/json"
	"os"
	"time"

	utils "Telegram/Core/Utils"
)

type Config struct {
}

type Subscriptions struct {
	Subs []struct {
		SubscriptionType int `json:"subscription_type"`
		Delay            int `json:"delay"`
	}
}

func WaitForChanges(c *Config, path string) {
	for {
		config := LoadConfig(path)

		if config != *c {
			*c = config
		}

		time.Sleep(time.Millisecond * 100)
	}
}

func LoadJson(file string, c any) {
	jsonFile, err := os.Open(file)

	if err != nil {
		utils.LogPanic("%v", err)
	}

	defer jsonFile.Close()

	err = json.NewDecoder(jsonFile).Decode(&c)

	if err != nil {
		utils.LogPanic("%v", err)
	}
}
