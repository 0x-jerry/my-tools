package controller

import "strings"

const (
	MaxFallbackWhitelist = 100
	maxProcessNameRunes  = 128
)

// NormalizeFallbackWhitelist trims, deduplicates and validates process names.
func NormalizeFallbackWhitelist(entries []string) ([]string, error) {
	out := make([]string, 0, len(entries))
	seen := make(map[string]bool, len(entries))
	for _, raw := range entries {
		name := strings.TrimSpace(raw)
		if name == "" {
			continue
		}
		if len([]rune(name)) > maxProcessNameRunes {
			return nil, fieldError("fallbackWhitelist", "fallback-whitelist-entry-long")
		}
		key := processKey(name)
		if seen[key] {
			continue
		}
		seen[key] = true
		out = append(out, name)
	}
	if len(out) > MaxFallbackWhitelist {
		return nil, fieldError("fallbackWhitelist", "fallback-whitelist-limit")
	}
	return out, nil
}

func processKey(name string) string {
	key := strings.ToLower(strings.TrimSpace(name))
	return strings.TrimSuffix(key, ".exe")
}

// FallbackAllowed reports whether an empty whitelist or one containing process
// allows clipboard fallback for a target application.
func (s Settings) FallbackAllowed(process string) bool {
	if len(s.FallbackWhitelist) == 0 {
		return true
	}
	key := processKey(process)
	if key == "" {
		return false
	}
	for _, entry := range s.FallbackWhitelist {
		if processKey(entry) == key {
			return true
		}
	}
	return false
}
