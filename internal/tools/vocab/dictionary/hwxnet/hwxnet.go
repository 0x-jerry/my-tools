package hwxnet

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"

	"golang.org/x/net/html"

	"my-tools/internal/tools/vocab/dictionary"
	"my-tools/internal/tools/vocab/locales"
)

// HwxnetZH implements the Chinese adapter backed by zd.hwxnet.com search HTML.
type HwxnetZH struct {
	client  *http.Client
	baseURL string
}

// New returns the adapter used for Chinese terms.
func New(client *http.Client) *HwxnetZH {
	if client == nil {
		client = http.DefaultClient
	}
	return &HwxnetZH{client: client, baseURL: "https://zd.hwxnet.com"}
}

// ID stays wiktionary-zh so previously saved entries keep resolving their source.
func (a *HwxnetZH) ID() string             { return "wiktionary-zh" }
func (a *HwxnetZH) Name() string           { return locales.DictHwxnet() }
func (a *HwxnetZH) SourceLanguage() string { return dictionary.LanguageChinese }
func (a *HwxnetZH) TargetLanguage() string { return dictionary.LanguageChinese }

func (a *HwxnetZH) Supports(fromLang, toLang string) bool {
	return fromLang == dictionary.LanguageChinese && toLang == dictionary.LanguageChinese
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

func (a *HwxnetZH) Lookup(ctx context.Context, term string) (dictionary.Result, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return dictionary.Result{}, dictionary.ErrNotFound
	}
	target := a.searchURL(term)
	body, err := dictionary.Fetch(ctx, a.client, target, "text/html")
	if err != nil {
		return dictionary.Result{}, err
	}
	result, err := parseHTML(string(body))
	if err != nil {
		return dictionary.Result{}, err
	}
	result = dictionary.NormalizeResult(term, result)
	if len(result.Definitions) == 0 {
		return dictionary.Result{}, errors.New("hwxnet: no definitions")
	}
	return result, nil
}

func parseHTML(page string) (dictionary.Result, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return dictionary.Result{}, fmt.Errorf("hwxnet: parse HTML: %w", err)
	}
	basic := dictionary.FindElement(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && dictionary.HasClass(n, "view_con") && dictionary.HasClass(n, "con_basic")
	})
	if basic == nil {
		return dictionary.Result{}, dictionary.ErrNotFound
	}
	var result dictionary.Result
	var pronunciations []string
	dictionary.WalkElements(basic, func(n *html.Node) {
		if n.Data != "p" {
			return
		}
		txt := dictionary.NodeText(n)
		switch {
		case strings.HasPrefix(txt, "●"):
			if span := dictionary.FindElement(n, func(c *html.Node) bool {
				return c.Type == html.ElementNode && dictionary.HasClass(c, "pinyin")
			}); span != nil {
				if pinyin := cleanPinyin(dictionary.NodeText(span)); pinyin != "" {
					pronunciations = dictionary.AppendUnique(pronunciations, pinyin)
				}
			}
		case strings.HasPrefix(txt, "◎"):
			meaning := strings.TrimSpace(strings.TrimPrefix(txt, "◎"))
			if meaning != "" {
				result.Definitions = append(result.Definitions, dictionary.Definition{Meaning: meaning})
			}
		}
	})
	if intro := dictionary.FindElement(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && dictionary.HasClass(n, "introduce")
	}); intro != nil {
		dictionary.WalkElements(intro, func(n *html.Node) {
			if !dictionary.HasClass(n, "pinyin") {
				return
			}
			if pinyin := cleanPinyin(dictionary.NodeText(n)); pinyin != "" {
				pronunciations = dictionary.AppendUnique(pronunciations, pinyin)
			}
		})
	}
	result.Phonetic = strings.Join(pronunciations, ", ")
	if len(result.Definitions) == 0 {
		return dictionary.Result{}, errors.New("hwxnet: entry has no definitions")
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
