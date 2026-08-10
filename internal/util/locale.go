package util

import "strings"

// PreferredLanguage parses an Accept-Language header value and returns
// the best-matching supported locale tag, defaulting to English.
func PreferredLanguage(acceptLanguage string) string {
	for _, part := range strings.Split(acceptLanguage, ",") {
		tag := strings.TrimSpace(strings.SplitN(part, ";", 2)[0])
		if strings.HasPrefix(strings.ToLower(tag), "id") {
			return "id"
		}
	}
	return "en"
}
