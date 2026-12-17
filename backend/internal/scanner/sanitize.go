package scanner

import (
	"strings"
	"unicode"
)

const maxHeaderValueRunes = 255

func sanitizeHeaderValue(value string) string {
	return sanitizeHeaderValues([]string{value})
}

func SanitizeHeaderValue(value string) string {
	return sanitizeHeaderValue(value)
}

func sanitizeHeaderValues(values []string) string {
	var sanitized strings.Builder
	capacity := 0
	maxCapacity := maxHeaderValueRunes * 4
	for index, value := range values {
		if index > 0 {
			if capacity+2 > maxCapacity {
				capacity = maxCapacity
				break
			}
			capacity += 2
		}
		if len(value) > maxCapacity-capacity {
			capacity = maxCapacity
			break
		}
		capacity += len(value)
	}
	sanitized.Grow(capacity)
	runeCount := 0
	for index, value := range values {
		if index > 0 {
			if runeCount+2 > maxHeaderValueRunes {
				break
			}
			sanitized.WriteString(", ")
			runeCount += 2
		}
		for _, character := range value {
			if unicode.IsControl(character) {
				continue
			}
			if runeCount == maxHeaderValueRunes {
				return sanitized.String()
			}
			sanitized.WriteRune(character)
			runeCount++
		}
	}
	return sanitized.String()
}
