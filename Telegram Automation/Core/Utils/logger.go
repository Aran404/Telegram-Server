package utils

import (
	types "Telegram/Core/Types"
	"fmt"
	"os"
	"time"

	"github.com/gookit/color"
)

func GetTime() string {
	return time.Now().Format("15:04:05")
}

func GetExplicitTime() string {
	return time.Now().Format("01-02-2006 15:04:05")
}

func LogError(format string, content ...any) {
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=ff0033>!</><fg=81e0f7>] </><fg=ff0000>%v\n</>", GetTime(), fmt.Sprintf(format, content...))
	LogMessages[int, string](types.Error, fmt.Sprintf(format, content))
}

func LogInfo(format string, content ...any) {
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=3d85c6>/</><fg=81e0f7>] </><fg=25e1fa>%v\n</>", GetTime(), fmt.Sprintf(format, content...))
	LogMessages[int, string](types.Info, fmt.Sprintf(format, content))
}

func LogInput(format string, content ...any) string {
	var Object string
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=ff3098>?</><fg=81e0f7>] </><fg=ff3098>%v: </>", GetTime(), fmt.Sprintf(format, content...))
	fmt.Scanln(&Object)

	return Object
}

func LogPanic(format string, content ...any) {
	color.Printf("<fg=81e0f7>[</><fg=7851a9>%v</><fg=81e0f7>]</><fg=81e0f7>[</><fg=ff0033>!!</><fg=81e0f7>] </><fg=EE4B2B>%v\n</>", GetTime(), fmt.Sprintf(format, content...))
	LogMessages[int, string](types.Fatal, fmt.Sprintf(format, content))
	time.Sleep(1 * time.Second)
	os.Exit(0)
}
