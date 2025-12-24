package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

// Convert определяет текст или Морзе и конвертирует
func Convert(input string) (string, error) {
	if input == "" {
		return "", errors.New("пустая строка")
	}

	trimmed := strings.TrimSpace(input)
	if trimmed == "" {
		return "", errors.New("строка содержит только пробелы")
	}

	if isMorseCode(trimmed) {
		return morse.ToText(trimmed), nil
	}

	return morse.ToMorse(trimmed), nil
}

// isMorseCode проверяет что это Морзе (только точки и тире)
func isMorseCode(s string) bool {
	words := strings.Fields(s)
	if len(words) == 0 {
		return false
	}

	for _, word := range words {
		for _, char := range word {
			if char != '.' && char != '-' {
				return false
			}
		}
	}

	return true
}
