package types

import (
	"encoding/json"
	"os"
	"time"

	utils "Telegram/Core/Utils"
)

type Config struct {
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

func LoadConfig(file string) Config {
	var config Config

	configFile, err := os.Open(file)

	if err != nil {
		utils.LogPanic("%v", err)
	}

	defer configFile.Close()

	err = json.NewDecoder(configFile).Decode(&config)

	if err != nil {
		utils.LogPanic("%v", err)
	}

	return config
}
