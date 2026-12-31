package users

import (
	"regexp"
	"strings"
)

var usernameSanitizer = regexp.MustCompile(`[^a-z0-9._-]+`)

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func deriveUsername(email string) string {
	local := email
	if at := strings.Index(email, "@"); at > 0 {
		local = email[:at]
	}
	local = strings.ToLower(strings.TrimSpace(local))
	local = usernameSanitizer.ReplaceAllString(local, ".")
	local = strings.Trim(local, ".-_")
	if len(local) < 3 {
		local = local + "user"
	}
	if len(local) > 100 {
		local = local[:100]
	}
	return local
}
