package main

import (
	"fmt"
	"os"
)

// Get the Users Hostname and return it
func getHostname() (string, error) {
	hostname, err := os.Hostname()
	if err != nil {
		return "", fmt.Errorf("Failed to get hostname %w", err)
	}
	return hostname, nil
}

func main() {
	// Save host information
	hostname, err := getHostname()
	if err != nil {
		hostname = "unknown"
	}
}
