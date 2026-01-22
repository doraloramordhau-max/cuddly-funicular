package service

import (
	"errors"
	"strings"
	"unicode"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

var ErrEmptyInput = errors.New("empty input")

func AutoConvert(data string) (string, error) {
	trimmed := strings.TrimSpace(data)
	if trimmed == "" {
		return "", ErrEmptyInput
	}

	if looksLikeMorse(trimmed) {
		return morse.ToText(normalizeSpaces(trimmed)), nil
	}

	return morse.ToMorse(trimmed), nil
}

func looksLikeMorse(s string) bool {
	for _, r := range s {
		switch {
		case r == '.' || r == '-' || unicode.IsSpace(r):
			// ok
		default:
			return false
		}
	}
	return true
}

func normalizeSpaces(s string) string {
	fields := strings.Fields(s)
	return strings.Join(fields, " ")
}
