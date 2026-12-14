package utils

import (
	"strings"
	"errors"
	"unicode"
)

func ValidateUsername(username string) error {
	username = strings.TrimSpace(username)

	if username == "" {
		return errors.New("missing username field")
	}

	if len(username) < 4 || len(username) > 50 {
		return errors.New("username must be between 4 and 50 characters")
	}

	if !AllLower(username) {
		return errors.New("please only use lowercase for username")
	}

	for _, char := range username {
		if !unicode.IsLetter(char) && !unicode.IsNumber(char) {
			return errors.New("username may only contain letters and numbers")
		}
	}

	return nil
}

func ValidateEmail(email string) error {
	email = strings.TrimSpace(email)

	if email == "" {
		return errors.New("missing email field")
	}

	if !AllLower(email) {
		return errors.New("please only use lowercase for email")
	}

	return nil
}
