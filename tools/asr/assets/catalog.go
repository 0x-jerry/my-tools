package assets

const (
	TinyASRCommit = "8bdecc4d2bdd3eb53f3c7961372f8b102ea86dd0"
	ModelCommit   = "fd84d0d9d53869464859e521b7e783ddae89f056"
	AssetVersion  = "tinyasr-10-1"
)

// Spec pins one downloaded file.
type Spec struct {
	URL    string
	Size   int64
	SHA256 string
}

// ModelSpec describes one language model bundle.
type ModelSpec struct {
	Language   string
	DetectCode string
	File       string
	Model      Spec
}

// Catalog pins every file the tool can download.
type Catalog struct {
	Wasm    Spec
	TinyLID Spec
	VAD     Spec
	Models  map[string]ModelSpec
}

// DefaultCatalog contains the reviewed upstream versions.
func DefaultCatalog() Catalog {
	return Catalog{
		Wasm: Spec{
			URL:    "https://raw.githubusercontent.com/dkaraush/tinyasr/" + TinyASRCommit + "/web/tinyasr.wasm",
			Size:   885977,
			SHA256: "feaf674f85b66ff80243397f3c10f103d5eef92ffae277490601ea45af2eb0e7",
		},
		TinyLID: Spec{
			URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/tinylid.bin.gz",
			Size:   3877996,
			SHA256: "40237963d6012b31ac8a62a3efe887f0a1a1a07ed6dd99bf0b3e48b739029876",
		},
		VAD: Spec{
			URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/silero_vad.onnx.gz",
			Size:   1936861,
			SHA256: "4f4fd094f7d05a852d037c5c190c91fd2c0b87047f4f788da63ad7322e7fbc13",
		},
		Models: map[string]ModelSpec{
			"zh": {
				Language: "zh", DetectCode: "zh-Hans", File: "model.tzf",
				Model: Spec{
					URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/zh.tzf.gz",
					Size:   37248428,
					SHA256: "533cd1ccf30fc6f4e0308dfa81f80f0323bacc51a927c1850a24e7a8e176bb59",
				},
			},
			"en": {
				Language: "en", DetectCode: "en", File: "model.tzf",
				Model: Spec{
					URL:    "https://huggingface.co/TelegramMessenger/TinyASR/resolve/" + ModelCommit + "/models/en-es-it-pt.tzf.gz",
					Size:   32201841,
					SHA256: "7f2dcfcf16abd076769291aff538afa48ae08697c1ec69b90c7b9896f28b2e20",
				},
			},
		},
	}
}

// Languages returns the supported language codes in display order.
func (c Catalog) Languages() []string { return []string{"zh", "en"} }
