package runtime

import "crypto/sha256"

type clipboardDigest struct {
	set    bool
	length int
	sum    [32]byte
}

func digestClipboard(text string) clipboardDigest {
	return clipboardDigest{set: true, length: len(text), sum: sha256.Sum256([]byte(text))}
}

func (d clipboardDigest) matches(text string) bool {
	return d.set && d.length == len(text) && d.sum == sha256.Sum256([]byte(text))
}
