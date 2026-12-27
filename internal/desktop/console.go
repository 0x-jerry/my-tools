package desktop

import (
	"slices"
	"strings"
)

func launchedByLink(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		return strings.HasPrefix(strings.ToLower(arg), "mytools:")
	})
}
