package main

import (
	"strings"
	"unicode"
)

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLowerSpecial(unicode.TurkishCase, text))
}
