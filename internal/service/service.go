package service

import (
	"errors"
	"strings"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/pkg/morse"
)

func isMorse(s string) bool {
	if s == "" {
		return false
	}
	hasSymbols := strings.ContainsAny(s, ".-")
	if !hasSymbols {
		return false
	}
	onlyValidChars := " .-"
	for _, char := range s {
		if !strings.ContainsRune(onlyValidChars, char) {
			return false
		}
	}

	return true
}

func ConvertMorse(input string) (string, error) {
	if input == "" {
		return "", errors.New("входная строка пустая")
	}

	isInputMorse := isMorse(input)
	if isInputMorse {
		result := morse.ToText(input)
		if result == "" {
			return "", errors.New("конвертация морзе в текст привела к пустой строке")
		}
		return result, nil
	} else {
		result := morse.ToMorse(input)
		if result == "" {
			return "", errors.New("конвертация текста в морзе привела к пустой строке")
		}
		return result, nil
	}
}
