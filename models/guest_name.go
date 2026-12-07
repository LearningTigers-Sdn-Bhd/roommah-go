package models

import (
	"slices"
	"strings"
	"unicode"

	"golang.org/x/text/unicode/norm"
)

func NormalizeGuestName(name string) string {
	name = strings.ToLower(strings.TrimSpace(name))
	base := strings.NewReplacer("a/l", " ", "a/p", " ", "a / l", " ", "a / p", " ").Replace(norm.NFD.String(name))
	var normalized strings.Builder
	for _, char := range base {
		switch {
		case unicode.IsLetter(char) || unicode.IsNumber(char):
			normalized.WriteRune(char)
		case !unicode.IsMark(char):
			normalized.WriteByte(' ')
		}
	}
	words := strings.Fields(normalized.String())
	words = slices.DeleteFunc(words, func(word string) bool {
		switch word {
		case "bin", "binti", "bte", "bt", "b":
			return true
		default:
			return false
		}
	})
	slices.Sort(words)
	if len(words) == 0 {
		return name
	}
	return strings.Join(words, " ")
}
