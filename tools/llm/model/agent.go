package model

import (
	"regexp"
	"strings"
)

var agentPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{0,63}$`)

func NormalizeAgent(value string) string {
	return strings.ToLower(strings.TrimSpace(value))
}

func ValidAgent(value string) bool {
	return agentPattern.MatchString(value)
}
