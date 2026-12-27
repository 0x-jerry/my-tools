package vocab

import (
	"net/http"

	"my-tools/internal/tools/vocab/dictionary"
)

func newDictionaryRegistry(client *http.Client) (*dictionary.Registry, error) {
	return dictionary.NewRegistry(
		dictionary.NewFreeDictionary(client),
		dictionary.NewHwxnetZH(client),
		dictionary.NewQianpZH(client),
	)
}
