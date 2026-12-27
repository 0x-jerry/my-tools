package desktop

import (
	"log"
	"os"
	"slices"
	"strings"

	"my-tools/internal/deeplink"
	"my-tools/internal/nativemsg"
)

const nativeMessagingFlag = "--native-messaging"

func IsNativeMessaging(args []string) bool {
	return launchedByLinkFlag(args) || hasExtensionOriginArg(args)
}

func hasExtensionOriginArg(args []string) bool {
	return slices.ContainsFunc(args, hasExtensionOrigin)
}

func launchedByLinkFlag(args []string) bool {
	return slices.ContainsFunc(args, func(arg string) bool {
		return strings.EqualFold(arg, nativeMessagingFlag)
	})
}

func hasExtensionOrigin(arg string) bool {
	return strings.HasPrefix(strings.ToLower(arg), "chrome-extension://")
}

func RunNativeMessaging() int {
	err := nativemsg.Serve(os.Stdin, os.Stdout, func(word string) error {
		log.Printf("native messaging: received vocab add %q", word)
		return launchApp(deeplink.VocabAddURL(word))
	})
	if err != nil {
		log.Printf("native messaging: %v", err)
		return 1
	}
	return 0
}
