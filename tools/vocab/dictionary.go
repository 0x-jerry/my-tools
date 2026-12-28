package vocab

import (
	"net/http"

	"my-tools/tools/vocab/dictionary"
	"my-tools/tools/vocab/dictionary/cambridge"
	"my-tools/tools/vocab/dictionary/hwxnet"
)

func newDictionaryRegistry(client *http.Client) (*dictionary.Registry, error) {
	return dictionary.NewRegistry(
		cambridge.New(client),
		hwxnet.New(client),
	)
}
