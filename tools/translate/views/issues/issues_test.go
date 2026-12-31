package issues

import (
	"testing"

	"my-tools/tools/translate/locales"
)

func TestTextMapsIssuesAndKeepsUnknownDetail(t *testing.T) {
	m := locales.In("zh-Hans")
	if got := Text(m, "input", "long"); got != "文字不能超过 10000 个字符。" {
		t.Fatalf("long = %q", got)
	}
	if got := Text(m, "install", "disk"); got != "下载模型失败：disk" {
		t.Fatalf("install = %q", got)
	}
	if got := Text(m, "other", "detail"); got != "detail" {
		t.Fatalf("unknown = %q", got)
	}
}
