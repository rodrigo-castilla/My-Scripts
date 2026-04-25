package main

import (
	"os"
	"path/filepath"
)

func main() {
	url := os.Getenv("QUTE_URL")

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return
	}

	jsonFile := filepath.Join(homeDir, ".config", "qutebrowser", "test.json")

	bytesArray, err := os.ReadFile(jsonFile)

	if err == nil {
		data := append(bytesArray, []byte(url+"\n")...)
		os.WriteFile(jsonFile, data, 0644)
	} else {
		fullErr := "error: " + err.Error() + "\n"
		os.WriteFile(jsonFile, []byte(fullErr), 0644)
	}
}
