package utils

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"strings"
	"sync"
	"time"

	logger "Telegram/Core/Log"
)

var (
	mutex sync.Mutex
	chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz123456789"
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
		logger.LogPanic("%v", err)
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
		logger.LogPanic("%v", err)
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
		logger.LogPanic("%v", err)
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

func RandStr(n int) string {
	var s string

	for i := 0; i < n; i++ {
		rand.Seed(time.Now().Unix())
		s += fmt.Sprintf("%v", chars[rand.Intn(len(chars))])
	}

	return s
}

func GetAllFiles(path string) []os.DirEntry {
	entries, err := os.ReadDir(path)

	if err != nil {
		logger.LogPanic("Could not get all the files: %v, Error: %v", path, err.Error())
	}

	return entries
}
