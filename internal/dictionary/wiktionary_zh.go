package dictionary

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"unicode/utf8"

	"golang.org/x/net/html"
)

// WiktionaryZH implements the Chinese adapter backed by the MediaWiki parse
// API of zh.wiktionary.org.
type WiktionaryZH struct {
	client  *http.Client
	baseURL string
}

// NewWiktionaryZH returns the wiktionary-zh adapter.
func NewWiktionaryZH(client *http.Client) *WiktionaryZH {
	if client == nil {
		client = http.DefaultClient
	}
	return &WiktionaryZH{client: client, baseURL: "https://zh.wiktionary.org"}
}

func (a *WiktionaryZH) ID() string   { return "wiktionary-zh" }
func (a *WiktionaryZH) Name() string { return "Wiktionary（中文）" }

func (a *WiktionaryZH) Supports(term string) bool {
	return hasHan(term)
}

type wikiParseResponse struct {
	Parse *struct {
		Title string          `json:"title"`
		Text  json.RawMessage `json:"text"`
	} `json:"parse"`
	Error *struct {
		Code string `json:"code"`
		Info string `json:"info"`
	} `json:"error"`
}

var errNoStructure = errors.New("wiktionary: no recognizable entry structure")

func (a *WiktionaryZH) Lookup(ctx context.Context, term string) (Result, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return Result{}, ErrNotFound
	}
	q := url.Values{}
	q.Set("action", "parse")
	q.Set("page", term)
	q.Set("prop", "text")
	q.Set("format", "json")
	q.Set("formatversion", "2")
	q.Set("redirects", "1")
	target := strings.TrimRight(a.baseURL, "/") + "/w/api.php?" + q.Encode()
	body, err := fetch(ctx, a.client, target, "application/json")
	if err != nil {
		return Result{}, err
	}
	var resp wikiParseResponse
	if err := json.Unmarshal(body, &resp); err != nil {
		return Result{}, fmt.Errorf("wiktionary: decode API response: %w", err)
	}
	if resp.Error != nil {
		code := strings.ToLower(resp.Error.Code)
		if strings.Contains(code, "missing") || strings.Contains(code, "notfound") || strings.Contains(code, "nosuch") {
			return Result{}, ErrNotFound
		}
		return Result{}, fmt.Errorf("wiktionary: API error %s: %s", resp.Error.Code, resp.Error.Info)
	}
	if resp.Parse == nil {
		return Result{}, errors.New("wiktionary: API response has no parse object")
	}
	pageHTML, err := decodeWikiText(resp.Parse.Text)
	if err != nil {
		return Result{}, err
	}
	result, err := parseWiktionaryHTML(pageHTML)
	if err != nil {
		return Result{}, err
	}
	result = normalizeResult(term, result)
	if len(result.Definitions) == 0 {
		return Result{}, errNoStructure
	}
	return result, nil
}

func decodeWikiText(raw json.RawMessage) (string, error) {
	if len(raw) == 0 || string(raw) == "null" {
		return "", errors.New("wiktionary: API response has no page text")
	}
	var text string
	if err := json.Unmarshal(raw, &text); err == nil {
		return text, nil
	}
	var obj struct {
		Star string `json:"*"`
	}
	if err := json.Unmarshal(raw, &obj); err != nil || obj.Star == "" {
		return "", errors.New("wiktionary: unexpected page text shape")
	}
	return obj.Star, nil
}

type docMode int

const (
	modeNone docMode = iota
	modeDefinitions
	modeExamples
)

type parseState struct {
	mode       docMode
	definition []Definition
	examples   []string
}

func parseWiktionaryHTML(pageHTML string) (Result, error) {
	doc, err := html.Parse(strings.NewReader(pageHTML))
	if err != nil {
		return Result{}, fmt.Errorf("wiktionary: parse HTML: %w", err)
	}
	root := findParserOutput(doc)
	if root == nil {
		return Result{}, fmt.Errorf("%w: missing article body", errNoStructure)
	}
	result := Result{
		Phonetic: extractPronunciation(root),
	}
	state := &parseState{}
	walkContent(root, state)
	result.Definitions = state.definition
	result.Examples = state.examples
	if len(result.Definitions) == 0 {
		return Result{}, fmt.Errorf("%w: no definitions", errNoStructure)
	}
	return result, nil
}

func findParserOutput(n *html.Node) *html.Node {
	var found *html.Node
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if found != nil {
			return
		}
		if node.Type == html.ElementNode && hasClass(node, "mw-parser-output") {
			found = node
			return
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return found
}

func extractPronunciation(root *html.Node) string {
	var pron *html.Node
	var ipas []string
	var collectIPA func(*html.Node)
	collectIPA = func(n *html.Node) {
		if n.Type == html.ElementNode && hasClass(n, "IPA") {
			if txt := cleanText(n); txt != "" {
				ipas = appendUnique(ipas, txt)
			}
			return
		}
		if n.Type == html.ElementNode && (n.Data == "script" || n.Data == "style") {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			collectIPA(c)
		}
	}
	var findPron func(*html.Node)
	findPron = func(n *html.Node) {
		if pron != nil {
			return
		}
		if n.Type == html.ElementNode && hasClass(n, "pronunciations") {
			pron = n
			return
		}
		if n.Type == html.ElementNode && hasClass(n, "toc") {
			return
		}
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			findPron(c)
		}
	}
	findPron(root)
	collectIPA(root)
	if pron != nil {
		text := cleanText(pron)
		if pinyin := extractPinyin(text); pinyin != "" {
			return pinyin
		}
	}
	if len(ipas) > 0 {
		return strings.Join(ipas, " / ")
	}
	if pron != nil {
		text := cleanText(pron)
		if len(text) > 120 {
			text = text[:120]
		}
		return text
	}
	return ""
}

func extractPinyin(text string) string {
	idx := strings.Index(text, "拼音")
	if idx < 0 {
		return ""
	}
	rest := text[idx+len("拼音"):]
	// The label is commonly "拼音 ) ：" or "拼音：".
	if colon := strings.IndexAny(rest, "：:"); colon >= 0 && colon <= 12 {
		_, size := utf8.DecodeRuneInString(rest[colon:])
		rest = rest[colon+size:]
	} else {
		return ""
	}
	for _, stop := range []string{"（", "(", "注音", "IPA", "粵拼", "粤拼"} {
		if i := strings.Index(rest, stop); i >= 0 {
			rest = rest[:i]
		}
	}
	rest = strings.TrimSpace(rest)
	rest = strings.ReplaceAll(rest, "，", ",")
	rest = strings.Join(strings.Fields(strings.ReplaceAll(rest, ",", " , ")), " ")
	rest = strings.ReplaceAll(rest, " ,", ",")
	return strings.TrimSpace(rest)
}

func walkContent(n *html.Node, state *parseState) {
	if n.Type == html.ElementNode {
		tag := n.Data
		if tag == "table" || tag == "script" || tag == "style" || tag == "sup" || tag == "noscript" {
			return
		}
		if hasClass(n, "toc") || hasClass(n, "mw-editsection") || hasClass(n, "navbox") ||
			hasClass(n, "printfooter") || hasClass(n, "catlinks") || hasClass(n, "mw-references-wrap") ||
			hasClass(n, "reference") || hasClass(n, "noprint") {
			return
		}
		if isHeadingTag(tag) {
			heading := cleanText(n)
			state.mode = modeNone
			switch heading {
			case "釋義", "释义", "意思", "定義", "定义":
				state.mode = modeDefinitions
			default:
				if strings.Contains(heading, "例句") || strings.Contains(heading, "示例") || strings.Contains(heading, "用例") {
					state.mode = modeExamples
				}
			}
			return
		}
		if state.mode == modeDefinitions && tag == "li" {
			txt := cleanText(n)
			if txt != "" && !isBoilerplate(txt) {
				state.definition = append(state.definition, Definition{Meaning: txt})
			}
			return
		}
		if state.mode == modeExamples && (tag == "li" || tag == "dd") {
			txt := cleanText(n)
			if txt != "" {
				state.examples = appendUnique(state.examples, txt)
			}
			return
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		walkContent(c, state)
	}
}

func isBoilerplate(s string) bool {
	return strings.Contains(s, "{{") ||
		strings.Contains(s, "需要翻譯") ||
		strings.Contains(s, "需要翻译") ||
		strings.Contains(s, "此條目沒有列出任何參考") ||
		strings.Contains(s, "此条目没有列出任何参考")
}

func isHeadingTag(tag string) bool {
	switch tag {
	case "h2", "h3", "h4", "h5", "h6":
		return true
	default:
		return false
	}
}

func hasClass(n *html.Node, class string) bool {
	for _, a := range n.Attr {
		if a.Key != "class" {
			continue
		}
		for _, token := range strings.Fields(a.Val) {
			if token == class {
				return true
			}
		}
	}
	return false
}

func cleanText(n *html.Node) string {
	var b strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			b.WriteString(node.Data)
			b.WriteByte(' ')
			return
		}
		if node.Type == html.ElementNode {
			switch node.Data {
			case "script", "style", "sup", "noscript":
				return
			}
			if hasClass(node, "mw-editsection") || hasClass(node, "reference") {
				return
			}
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return strings.Join(strings.Fields(b.String()), " ")
}

func appendUnique[T comparable](items []T, item T) []T {
	for _, existing := range items {
		if existing == item {
			return items
		}
	}
	return append(items, item)
}
