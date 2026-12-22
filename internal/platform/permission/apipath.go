package permission

import (
	"strings"
	"unicode"
)

// NormalizeAPIPath replaces numeric path segments with :id so stored routes can match requests.
func NormalizeAPIPath(path string) string {
	if path == "" {
		return path
	}
	parts := strings.Split(path, "/")
	for i, part := range parts {
		if part != "" && (isDigits(part) || isSessionID(part)) {
			parts[i] = ":id"
		}
	}
	return strings.Join(parts, "/")
}

func isDigits(value string) bool {
	for _, r := range value {
		if !unicode.IsDigit(r) {
			return false
		}
	}
	return true
}

func isSessionID(value string) bool {
	if len(value) != 32 {
		return false
	}
	for _, r := range value {
		if (r < '0' || r > '9') && (r < 'a' || r > 'f') {
			return false
		}
	}
	return true
}
