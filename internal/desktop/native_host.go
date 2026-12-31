package desktop

import (
	"log"
	"os"
	"slices"
	"strings"

	"my-tools/internal/nativemsg"
	"my-tools/internal/tool"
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

func RunNativeMessaging(registry *tool.Registry) int {
	err := nativemsg.Serve(os.Stdin, os.Stdout, func(req nativemsg.Request) error {
		link, err := registry.NativeLink(req.Tool, req.Data)
		if err != nil {
			return err
		}
		log.Printf("native messaging: dispatch tool %q", req.Tool)
		return launchApp(link)
	})
	if err != nil {
		log.Printf("native messaging: %v", err)
		return 1
	}
	return 0
}
