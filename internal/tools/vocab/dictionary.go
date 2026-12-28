package vocab

import (
	"net/http"

	"my-tools/internal/tools/vocab/dictionary"
	"my-tools/internal/tools/vocab/dictionary/cambridge"
	"my-tools/internal/tools/vocab/dictionary/hwxnet"
)

func newDictionaryRegistry(client *http.Client) (*dictionary.Registry, error) {
	return dictionary.NewRegistry(
		cambridge.New(client),
		hwxnet.New(client),
	)
}
