package utils

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func ConfirmAction(format string, args ...interface{}) bool {
	message := fmt.Sprintf(format, args...)
	fmt.Printf("\033[1;33m⚠ %s [y/N]: \033[0m", message)

	reader := bufio.NewReader(os.Stdin)
	input, err := reader.ReadString('\n')
	if err != nil {
		Log.Errorf("Failed to read input: %v", err)
		return false
	}

	input = strings.TrimSpace(strings.ToLower(input))
	return input == "y" || input == "yes"
}
