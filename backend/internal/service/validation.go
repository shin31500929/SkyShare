package service

import (
	"fmt"
	"regexp"
	"strings"
)

var usernamePattern = regexp.MustCompile(`^[a-zA-Z0-9_]{3,30}$`)

// normalizeUsername trims and validates a username.
func normalizeUsername(username string) (string, error) {
	username = strings.TrimSpace(username)

	if !usernamePattern.MatchString(username) {
		return "", fmt.Errorf(
			"%w: username must be 3-30 characters and contain only letters, numbers, and underscores",
			ErrInvalidInput,
		)
	}

	return username, nil
}
