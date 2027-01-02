package tinyasr

import (
	"my-tools/tools/asr/adapter"
	"my-tools/tools_kit/downloader"
)

const (
	TinyASRCommit = "8bdecc4d2bdd3eb53f3c7961372f8b102ea86dd0"
	ModelCommit   = "fd84d0d9d53869464859e521b7e783ddae89f056"
	AssetVersion  = "tinyasr-10-1"
)

type ModelSpec struct {
	Language   string
	DetectCode string
	File       string
	Model      downloader.Spec
}

type Catalog struct {
	Wasm    downloader.Spec
	TinyLID downloader.Spec
	VAD     downloader.Spec
	Models  map[string]ModelSpec
}

func DefaultCatalog() Catalog {
	return Catalog{
		Wasm: downloader.Spec{
			URL:    "https://raw.githubusercontent.com/dkaraush/tinyasr/" + TinyASRCommit + "/web/tinyasr.wasm",
			Size:   885977,
			SHA256: "feaf674f85b66ff80243397f3c10f103d5eef92ffae277490601ea45af2eb0e7",
		},
		TinyLID: downloader.Spec{
			URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/tinylid.bin.gz",
			Size:   3877996,
			SHA256: "40237963d6012b31ac8a62a3efe887f0a1a1a07ed6dd99bf0b3e48b739029876",
		},
		VAD: downloader.Spec{
			URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/silero_vad.onnx.gz",
			Size:   1936861,
			SHA256: "4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13",
		},
		Models: map[string]ModelSpec{
			"zh": {
				Language: "zh", DetectCode: "zh-Hans", File: "model.tzf",
				Model: downloader.Spec{
					URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/zh.tzf.gz",
					Size:   37248428,
					SHA256: "533cd1ccf30fc6f4e0308dfa81f80f0323bacc51a927c1850a24e7a8e176bb59",
				},
			},
			"en": {
				Language: "en", DetectCode: "en", File: "model.tzf",
				Model: downloader.Spec{
					URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/en-es-it-pt.tzf.gz",
					Size:   32201841,
					SHA256: "7f2dcfcf16abd076769291aff538afa48ae08697c1ec69b90c7b9896f28b2e20",
				},
			},
		},
	}
}

func (c Catalog) Languages() []string { return []string{"zh", "en"} }

const (
	AssetEngine = "engine"
)

func ModelAssetID(language string) string { return "model:" + language }

func DefaultSpec() adapter.Spec {
	return adapter.Spec{
		ID:   "tinyasr",
		Name: "TinyASR",
		Languages: []adapter.Language{
			{Code: "zh", DetectCode: "zh-Hans"},
			{Code: "en", DetectCode: "en"},
		},
		Assets: []adapter.Asset{
			{ID: AssetEngine, Kind: adapter.AssetEngine},
			{ID: ModelAssetID("zh"), Kind: adapter.AssetModel, Language: "zh"},
			{ID: ModelAssetID("en"), Kind: adapter.AssetModel, Language: "en"},
		},
		SupportsLanguageID: true,
		Attribution: adapter.Attribution{
			LicenseName:    "GPL-3.0-or-later",
			SourceURL:      "https://github.com/dkaraush/tinyasr",
			ModelSourceURL: "https://huggingface.co/TelegramMessenger/TinyASR",
		},
	}
}
