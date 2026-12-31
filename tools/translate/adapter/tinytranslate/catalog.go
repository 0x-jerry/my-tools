package tinytranslate

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"

	"my-tools/tools/translate/adapter"
)

const (
	AssetCore = "core"
	CoreFile  = "core.ttpack"
	maxUnpack = 512 << 20
)

//go:embed catalog.json
var catalogJSON []byte

type FileSpec struct {
	URL     string `json:"url"`
	Size    int64  `json:"size"`
	GitSHA1 string `json:"gitSha1"`
}

type languageSpec struct {
	Code string   `json:"code"`
	Name string   `json:"name"`
	Lang FileSpec `json:"lang"`
	In   FileSpec `json:"in"`
	Out  FileSpec `json:"out"`
}

type catalogData struct {
	Version   int            `json:"version"`
	Commit    string         `json:"commit"`
	Wasm      FileSpec       `json:"wasm"`
	Core      FileSpec       `json:"core"`
	Languages []languageSpec `json:"languages"`
}

type Catalog struct {
	Version   int
	Commit    string
	Wasm      FileSpec
	Core      FileSpec
	Languages []languageSpec
}

var sha1Pattern = regexp.MustCompile(`^[0-9a-f]{40}$`)

func LoadCatalog() (Catalog, error) {
	var raw catalogData
	if err := json.Unmarshal(catalogJSON, &raw); err != nil {
		return Catalog{}, err
	}
	c := Catalog(raw)
	if c.Version != 3 {
		return Catalog{}, fmt.Errorf("tinytranslate: unsupported format version %d", c.Version)
	}
	if c.Commit == "" || len(c.Languages) == 0 {
		return Catalog{}, errors.New("tinytranslate: empty catalog")
	}
	if err := validateFile(c.Wasm, "web/tinytranslate.wasm", c.Commit); err != nil {
		return Catalog{}, err
	}
	if err := validateFile(c.Core, "models/core.ttpack.gz", c.Commit); err != nil {
		return Catalog{}, err
	}
	seen := map[string]bool{}
	for _, lang := range c.Languages {
		if lang.Code == "" || lang.Name == "" || seen[lang.Code] {
			return Catalog{}, fmt.Errorf("tinytranslate: invalid language %q", lang.Code)
		}
		seen[lang.Code] = true
		for _, item := range []struct {
			name string
			file FileSpec
		}{
			{"models/" + lang.Code + ".ttpack.gz", lang.Lang},
			{"models/" + lang.Code + "_in.ttpack.gz", lang.In},
			{"models/" + lang.Code + "_out.ttpack.gz", lang.Out},
		} {
			if err := validateFile(item.file, item.name, c.Commit); err != nil {
				return Catalog{}, err
			}
		}
	}
	return c, nil
}

func validateFile(file FileSpec, name, commit string) error {
	if file.Size <= 0 || !sha1Pattern.MatchString(file.GitSHA1) {
		return fmt.Errorf("tinytranslate: invalid file metadata for %s", name)
	}
	want := "https://raw.githubusercontent.com/dkaraush/tinytranslate/" + commit + "/" + name
	if file.URL != want {
		return fmt.Errorf("tinytranslate: unexpected URL for %s", name)
	}
	u, err := url.Parse(file.URL)
	if err != nil || u.Scheme != "https" {
		return fmt.Errorf("tinytranslate: invalid URL for %s", name)
	}
	return nil
}

func (c Catalog) Spec() adapter.Spec {
	spec := adapter.Spec{
		ID:   "tinytranslate",
		Name: "TinyTranslate",
		Attribution: adapter.Attribution{
			License:   "Apache-2.0",
			SourceURL: "https://github.com/dkaraush/tinytranslate",
			ModelURL:  "https://github.com/dkaraush/tinytranslate/tree/" + c.Commit + "/models",
		},
	}
	for _, lang := range c.Languages {
		spec.Languages = append(spec.Languages, adapter.Language{Code: lang.Code, Name: lang.Name})
	}
	return spec
}

func (c Catalog) language(code string) (languageSpec, bool) {
	for _, lang := range c.Languages {
		if lang.Code == code {
			return lang, true
		}
	}
	return languageSpec{}, false
}

func (c Catalog) supports(from, to string) bool {
	if from == to || strings.TrimSpace(from) == "" || strings.TrimSpace(to) == "" {
		return false
	}
	_, okFrom := c.language(from)
	_, okTo := c.language(to)
	return okFrom && okTo
}

func assetID(kind, lang string) string {
	if lang == "" {
		return kind
	}
	return kind + ":" + lang
}

type requirement struct {
	asset adapter.Asset
	file  FileSpec
	name  string
	key   string
}

func (c Catalog) requirements(from, to string) ([]requirement, error) {
	src, ok := c.language(from)
	if !ok {
		return nil, adapter.ErrUnsupported
	}
	dst, ok := c.language(to)
	if !ok || from == to {
		return nil, adapter.ErrUnsupported
	}
	reqs := []requirement{
		{asset: adapter.Asset{ID: AssetCore, Kind: AssetCore, Bytes: c.Core.Size}, file: c.Core, name: CoreFile, key: "core-" + shortHash(c.Core.GitSHA1)},
	}
	add := func(kind string, lang languageSpec, file FileSpec, idLang string, suffix string) {
		id := assetID(kind, idLang)
		reqs = append(reqs, requirement{
			asset: adapter.Asset{ID: id, Kind: kind, Language: idLang, Bytes: file.Size},
			file:  file,
			name:  lang.Code + suffix + ".ttpack",
			key:   kind + "-" + idLang + "-" + shortHash(file.GitSHA1),
		})
	}
	add("lang", src, src.Lang, src.Code, "")
	add("in", src, src.In, src.Code, "_in")
	add("lang", dst, dst.Lang, dst.Code, "")
	add("out", dst, dst.Out, dst.Code, "_out")
	seen := map[string]bool{}
	out := reqs[:0]
	for _, req := range reqs {
		if seen[req.asset.ID] {
			continue
		}
		seen[req.asset.ID] = true
		out = append(out, req)
	}
	return out, nil
}

func shortHash(s string) string {
	if len(s) > 12 {
		return s[:12]
	}
	return s
}
