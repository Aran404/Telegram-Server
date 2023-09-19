package utils

import (
	types "Telegram/Core/Types"
	"fmt"
	"time"

	"github.com/charmbracelet/log"
)

func GetExplicitTime() string {
	return time.Now().Format("01-02-2006 15:04:05")
}

func LogError(format string, content ...any) {
	log.Error(fmt.Sprintf(format, content...))
	LogMessages[int, string](types.Error, fmt.Sprintf(format, content))
}

func LogInfo(format string, content ...any) {
	log.Info(fmt.Sprintf(format, content...))
	LogMessages[int, string](types.Info, fmt.Sprintf(format, content))
}

func LogPanic(format string, content ...any) {
	LogMessages[int, string](types.Fatal, fmt.Sprintf(format, content))
	log.Fatal(fmt.Sprintf(format, content...))
}
