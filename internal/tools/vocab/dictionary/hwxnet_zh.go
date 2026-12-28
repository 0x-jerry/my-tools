package dictionary

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"my-tools/locales"
)

// HwxnetZH implements the Chinese adapter backed by zd.hwxnet.com search HTML.
type HwxnetZH struct {
	client  *http.Client
	baseURL string
}

// NewHwxnetZH returns the adapter used for Chinese terms.
func NewHwxnetZH(client *http.Client) *HwxnetZH {
	if client == nil {
		client = http.DefaultClient
	}
	return &HwxnetZH{client: client, baseURL: "https://zd.hwxnet.com"}
}

// ID stays wiktionary-zh so previously saved entries keep resolving their source.
func (a *HwxnetZH) ID() string             { return "wiktionary-zh" }
func (a *HwxnetZH) Name() string           { return locales.DictHwxnet() }
func (a *HwxnetZH) SourceLanguage() string { return LanguageChinese }
func (a *HwxnetZH) TargetLanguage() string { return LanguageChinese }

func (a *HwxnetZH) Supports(fromLang, toLang string) bool {
	return fromLang == LanguageChinese && toLang == LanguageChinese
}

func (a *HwxnetZH) searchURL(term string) string {
	q := url.Values{}
	q.Set("keyword", term)
	return strings.TrimRight(a.baseURL, "/") + "/search.do?" + q.Encode()
}

func (a *HwxnetZH) SourceURL(term string) string {
	term = strings.TrimSpace(term)
	if term == "" {
		return ""
	}
	return a.searchURL(term)
}

func (a *HwxnetZH) Lookup(ctx context.Context, term string) (Result, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return Result{}, ErrNotFound
	}
	target := a.searchURL(term)
	body, err := fetch(ctx, a.client, target, "text/html")
	if err != nil {
		return Result{}, err
	}
	result, err := parseHwxnetHTML(string(body))
	if err != nil {
		return Result{}, err
	}
	result.AudioURL = speechURL(chineseSpeechLanguage, term)
	result = normalizeResult(term, result)
	if len(result.Definitions) == 0 {
		return Result{}, errors.New("hwxnet: no definitions")
	}
	return result, nil
}

func parseHwxnetHTML(page string) (Result, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return Result{}, fmt.Errorf("hwxnet: parse HTML: %w", err)
	}
	basic := findElement(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && hasClass(n, "view_con") && hasClass(n, "con_basic")
	})
	if basic == nil {
		return Result{}, ErrNotFound
	}
	var result Result
	var pronunciations []string
	walkElements(basic, func(n *html.Node) {
		if n.Data != "p" {
			return
		}
		txt := nodeText(n)
		switch {
		case strings.HasPrefix(txt, "●"):
			if span := findElement(n, func(c *html.Node) bool {
				return c.Type == html.ElementNode && hasClass(c, "pinyin")
			}); span != nil {
				if pinyin := cleanPinyin(nodeText(span)); pinyin != "" {
					pronunciations = appendUnique(pronunciations, pinyin)
				}
			}
		case strings.HasPrefix(txt, "◎"):
			meaning := strings.TrimSpace(strings.TrimPrefix(txt, "◎"))
			if meaning != "" {
				result.Definitions = append(result.Definitions, Definition{Meaning: meaning})
			}
		}
	})
	if intro := findElement(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && hasClass(n, "introduce")
	}); intro != nil {
		walkElements(intro, func(n *html.Node) {
			if !hasClass(n, "pinyin") {
				return
			}
			if pinyin := cleanPinyin(nodeText(n)); pinyin != "" {
				pronunciations = appendUnique(pronunciations, pinyin)
			}
		})
	}
	result.Phonetic = strings.Join(pronunciations, ", ")
	if len(result.Definitions) == 0 {
		return Result{}, errors.New("hwxnet: entry has no definitions")
	}
	return result, nil
}

func cleanPinyin(raw string) string {
	s := strings.TrimSpace(raw)
	if i := strings.IndexFunc(s, func(r rune) bool { return r >= 0x3100 && r <= 0x312F }); i >= 0 {
		s = s[:i]
	}
	return strings.Join(strings.Fields(s), " ")
}
