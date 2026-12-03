package main

import (
	"fmt"
	"os"
	"strings"
)

// Get the Users Hostname and return it
func getHostname() (string, error) {
	Name, err := os.Hostname()
	if err != nil {
		return "", fmt.Errorf("Failed to get hostname %w", err)
	}
	return Name, nil
}

func getOs() (string, error) {
	// Read the file that stores OS name
	data, err := os.ReadFile("/etc/os-release")
	if err != nil {
		return "", fmt.Errorf("Failed to get OS %w", err)
	}

	// Split the lines from the file
	lines := strings.SplitSeq(string(data), "\n")

	// Search for PRETTY_NAME=
	for line := range lines {
		if name, ok := strings.CutPrefix(line, "PRETTY_NAME="); ok {
			return strings.Trim(name, `"`), nil
		}
	}
	return "", fmt.Errorf("PRETTY_NAME not found in /etc/os-release")
}

func getKernel() (string, error) {
	// Read the file that stores the kernel version
	data, err := os.ReadFile("/proc/version")
	if err != nil {
		return "", fmt.Errorf("Kernel name not found in /proc/version")
	}

	words := strings.Fields(string(data))
	if len(words) > 3 {
		words = words[:3]
	}

	return strings.Join(words, " "), nil
}

func main() {
	// Save host information
	operatingSystem, err := getOs()
	if err != nil {
		operatingSystem = "unknown"
	}

	hostname, err := getHostname()
	if err != nil {
		hostname = "unknown"
	}

	kernel, err := getKernel()
	if err != nil {
		kernel = "unknown"
	}

	fmt.Println("Os: ", operatingSystem)
	fmt.Println("Hostname: ", hostname)
	fmt.Println("Kernel: ", kernel)
}
