package mili

import (
	"errors"
	"fmt"
	"strings"
)

const (
	wasmURL  = "https://kevinzhow.github.io/mili-tts/bin/simd-a0ea72d975.wasm"
	modelRev = "c9bf052c2b6ae813397002a578d862d88e15d766"
	yomiURL  = "https://huggingface.co/kevinzhow/mili-tts/resolve/" + modelRev + "/mili-yomi-zh/mili-yomi-zh-q4_1.gguf"
	trunkURL = "https://huggingface.co/kevinzhow/mili-tts/resolve/" + modelRev + "/mili-tts-zh-en/mili-tts-zh-en-v0.3.0-trunk-pn1p0-q8_0.gguf"
	filmBase = "https://huggingface.co/kevinzhow/mili-tts/resolve/" + modelRev + "/mili-tts-zh-en/mili-tts-zh-en-v0.3.0-"
)

type FileSpec struct {
	URL    string
	Size   int64
	SHA256 string
}

type VoiceSpec struct {
	ID   string
	Name string
	Film FileSpec
}

type Catalog struct {
	Wasm   FileSpec
	Yomi   FileSpec
	Trunk  FileSpec
	Voices []VoiceSpec
}

func DefaultCatalog() Catalog {
	return Catalog{
		Wasm: FileSpec{
			URL:    wasmURL,
			Size:   4731936,
			SHA256: "a0ea72d975e96817b281dc63a1b1bee8bd972ba5e324f0922256aab1c257451c",
		},
		Yomi: FileSpec{
			URL:    yomiURL,
			Size:   1969088,
			SHA256: "fe32d8f5f578ffae197ff47a2e3851adc4b15ceafe1a2394245f40fe69d10a7d",
		},
		Trunk: FileSpec{
			URL:    trunkURL,
			Size:   5067648,
			SHA256: "7d906c8c849f80d1bec8a5b61e368c3bcbd0ac3d2d1cdcf8dfcf5fe550d3b5a6",
		},
		Voices: []VoiceSpec{
			{ID: "suqing", Name: "Suqing", Film: film("suqing", "0bda8bbb64a0ef5a8d24eca13f08332145273f5da3faa57625a42e9263547c08")},
			{ID: "linxi", Name: "Linxi", Film: film("linxi", "7165b0314f631c36df56e6b89367e212087c939e13638d444d749d0fd1bae85b")},
			{ID: "luchuan", Name: "Luchuan", Film: film("luchuan", "6e58988e787758a763e47332b47d80ca2c78d8492eabbaed4d6e4835bc118df6")},
		},
	}
}

func film(name, sha string) FileSpec {
	return FileSpec{
		URL:    filmBase + name + "-pn1p0-q8_0.film.gguf",
		Size:   128992,
		SHA256: sha,
	}
}

func (c Catalog) TotalBytes() int64 {
	total := c.Wasm.Size + c.Yomi.Size + c.Trunk.Size
	for _, v := range c.Voices {
		total += v.Film.Size
	}
	return total
}

func (c Catalog) Voice(id string) (VoiceSpec, bool) {
	for _, v := range c.Voices {
		if v.ID == id {
			return v, true
		}
	}
	return VoiceSpec{}, false
}

func (c Catalog) Validate() error {
	files := []struct {
		name string
		spec FileSpec
	}{
		{"wasm", c.Wasm},
		{"yomi", c.Yomi},
		{"trunk", c.Trunk},
	}
	for _, item := range files {
		if err := validateFile(item.name, item.spec); err != nil {
			return err
		}
	}
	if len(c.Voices) == 0 {
		return errors.New("tts: catalog has no voices")
	}
	seenID := map[string]bool{}
	for _, v := range c.Voices {
		if strings.TrimSpace(v.ID) == "" {
			return errors.New("tts: voice id is empty")
		}
		if seenID[v.ID] {
			return fmt.Errorf("tts: duplicate voice id %q", v.ID)
		}
		if err := validateFile(v.ID+" film", v.Film); err != nil {
			return err
		}
		seenID[v.ID] = true
	}
	return nil
}

func validateFile(name string, spec FileSpec) error {
	if !strings.HasPrefix(spec.URL, "https://") {
		return fmt.Errorf("tts: %s URL must use HTTPS", name)
	}
	if spec.Size <= 0 {
		return fmt.Errorf("tts: %s size must be positive", name)
	}
	if len(spec.SHA256) != 64 || strings.Trim(spec.SHA256, "0123456789abcdefABCDEF") != "" {
		return fmt.Errorf("tts: %s SHA-256 is invalid", name)
	}
	return nil
}
