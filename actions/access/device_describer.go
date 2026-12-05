package access

import (
	"regexp"
)

type uaRule struct {
	pattern *regexp.Regexp
	name    string
}

var osRules = []uaRule{
	{regexp.MustCompile(`iPhone|iPod`), "iOS"},
	{regexp.MustCompile(`iPad`), "iPadOS"},
	{regexp.MustCompile(`Android`), "Android"},
	{regexp.MustCompile(`CrOS`), "ChromeOS"},
	{regexp.MustCompile(`Windows`), "Windows"},
	{regexp.MustCompile(`Macintosh|Mac OS X`), "macOS"},
	{regexp.MustCompile(`Linux`), "Linux"},
}

var browserRules = []uaRule{
	{regexp.MustCompile(`Edg(e|A|iOS)?/`), "Edge"},
	{regexp.MustCompile(`OPR/|Opera`), "Opera"},
	{regexp.MustCompile(`SamsungBrowser/`), "Samsung Internet"},
	{regexp.MustCompile(`Firefox/|FxiOS/`), "Firefox"},
	{regexp.MustCompile(`Chrome/|CriOS/`), "Chrome"},
	{regexp.MustCompile(`Safari/`), "Safari"},
}

func DescribeDevice(userAgent string) string {
	browser := matchUA(browserRules, userAgent)
	osName := matchUA(osRules, userAgent)

	switch {
	case browser != "" && osName != "":
		return browser + " on " + osName
	case browser != "":
		return browser
	case osName != "":
		return osName
	default:
		return ""
	}
}

func matchUA(rules []uaRule, userAgent string) string {
	for _, r := range rules {
		if r.pattern.MatchString(userAgent) {
			return r.name
		}
	}
	return ""
}
