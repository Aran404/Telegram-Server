package utils

import (
	types "Telegram/Core/Types"
	"bufio"
	"fmt"
	"os"
	"runtime"
	"strings"
	"sync"

	"golang.org/x/exp/constraints"
)

var (
	mutex    sync.Mutex
	logMutex = &sync.Mutex{}
)

// Appends line to file
func AppendLine(filepath string, s string, m *sync.Mutex) error {
	m.Lock()
	defer m.Unlock()
	file, err := os.OpenFile(filepath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)

	if err != nil {
		return err
	}

	defer file.Close()

	if _, err = file.WriteString(s + "\n"); err != nil {
		return err
	}

	return nil
}

// Read lines of file
func Readlines(path string) []string {
	var Lines []string

	readFile, err := os.Open(path)

	if err != nil {
		LogPanic("%v", err)
	}

	defer readFile.Close()

	fileScanner := bufio.NewScanner(readFile)

	fileScanner.Split(bufio.ScanLines)

	for fileScanner.Scan() {
		Lines = append(Lines, fileScanner.Text())
	}

	return Lines
}

// Delete files contents
func DestroyFile(filepath string) {
	mutex.Lock()
	defer mutex.Unlock()
	file, err := os.OpenFile(filepath, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0600)

	if err != nil {
		LogPanic("%v", err)
	}

	defer file.Close()
}

// Deletes line from file
func DeleteLine(filepath, s string) {
	mutex.Lock()
	defer mutex.Unlock()

	lines := Readlines(filepath)

	file, err := os.OpenFile(filepath, os.O_WRONLY|os.O_TRUNC|os.O_CREATE, 0600)

	if err != nil {
		LogPanic("%v", err)
	}

	for _, line := range lines {
		if !strings.Contains(line, s) {
			file.WriteString(line + "\n")
		}
	}
}

// Checks if an array contains "s", does not check for equality; checks for similarities: strings.Contains().
func ArrayContains(arr []string, s string) bool {
	for _, v := range arr {
		if strings.Contains(v, s) {
			return true
		}
	}

	return false
}

// Removes duplicates from an array
func RemoveDupes(s []string) (rl []string) {
	contains := func(s string, sl []string) bool {
		for _, v := range sl {
			if v == s {
				return true
			}
		}

		return false
	}

	for _, v := range s {
		if !contains(v, rl) {
			rl = append(rl, v)
		}
	}

	return
}

// Removes item from an array. Pointer only.
func RemoveFromArray(arrP *[]string, s string) {
	arr := *arrP

	for i, v := range arr {
		if strings.Contains(v, s) {
			*arrP = append(arr[:i], arr[i+1:]...)
			return
		}
	}
}

func LogMessages[T constraints.Integer, S comparable](level T, message S) {
	var (
		stackTrace, log string
	)

	pc, fn, line, _ := runtime.Caller(1)
	stackTrace = fmt.Sprintf("%s[%s:%d]", runtime.FuncForPC(pc).Name(), fn, line)

	switch level {
	case types.Info:
		log = fmt.Sprintf("%s [INFO] %s -> %s", GetExplicitTime(), stackTrace, message)
	case types.Error:
		log = fmt.Sprintf("%s [ERROR] %s -> %s", GetExplicitTime(), stackTrace, message)
	case types.Fatal:
		log = fmt.Sprintf("%s [FATAL] %s -> %s", GetExplicitTime(), stackTrace, message)
	}

	if err := AppendLine("Logs/users.logs", log, logMutex); err != nil {
		LogError(err.Error())
		LogMessages[int, string](types.Error, fmt.Sprintf("Could not log message: %v, Error: %v".message, err.Error()))
	}
}
