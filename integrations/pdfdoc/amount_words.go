package pdfdoc

import (
	"strconv"
	"strings"

	"go.laravel.com/numeric"
)

func amountInWords(amount numeric.Decimal, currency string) string {
	wholeText, fraction, _ := strings.Cut(amount.Abs().Round(2).String(), ".")
	whole, _ := strconv.ParseInt(wholeText, 10, 64)
	cents, _ := strconv.ParseInt(fraction, 10, 64)
	major, minor := currency, "cents"
	if currency == "MYR" {
		major, minor = "Ringgit Malaysia", "sen"
	}
	words := major + " " + numberWords(whole)
	if cents > 0 {
		words += " and " + numberWords(cents) + " " + minor
	}
	return words + " only"
}

func numberWords(value int64) string {
	if value == 0 {
		return "zero"
	}
	parts := []string{}
	for _, scale := range []struct {
		value int64
		label string
	}{{1_000_000_000, "billion"}, {1_000_000, "million"}, {1_000, "thousand"}} {
		if value >= scale.value {
			parts = append(parts, numberWords(value/scale.value)+" "+scale.label)
			value %= scale.value
		}
	}
	if value >= 100 {
		parts = append(parts, numberWords(value/100)+" hundred")
		value %= 100
	}
	if value > 0 && len(parts) > 0 {
		parts = append(parts, "and")
	}
	underTwenty := [...]string{"", "one", "two", "three", "four", "five", "six", "seven", "eight", "nine", "ten", "eleven", "twelve", "thirteen", "fourteen", "fifteen", "sixteen", "seventeen", "eighteen", "nineteen"}
	if value >= 20 {
		tens := [...]string{"", "", "twenty", "thirty", "forty", "fifty", "sixty", "seventy", "eighty", "ninety"}
		word := tens[value/10]
		if value%10 > 0 {
			word += "-" + underTwenty[value%10]
		}
		parts = append(parts, word)
	} else if value > 0 {
		parts = append(parts, underTwenty[value])
	}
	return strings.Join(parts, " ")
}
