package model

import (
	"fmt"
	"strings"
)

func ChatTitle(prompt Prompt, text string) string {
	if strings.TrimSpace(text) == "" {
		return prompt.Name
	}
	return fmt.Sprintf("%s - %s", prompt.Name, snippet(text))
}

func snippet(s string) string {
	s = strings.TrimSpace(strings.ReplaceAll(s, "\n", " "))
	runes := []rune(s)
	if len(runes) > 40 {
		return string(runes[:40]) + "…"
	}
	return s
}
