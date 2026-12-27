package dictionary

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"golang.org/x/net/html"

	"my-tools/locales"
)

// QianpZH implements the Chinese adapter backed by zidian.qianp.com HTML.
type QianpZH struct {
	client  *http.Client
	baseURL string
}

// NewQianpZH returns the qianp-zh adapter.
func NewQianpZH(client *http.Client) *QianpZH {
	if client == nil {
		client = http.DefaultClient
	}
	return &QianpZH{client: client, baseURL: "https://zidian.qianp.com"}
}

func (a *QianpZH) ID() string   { return "qianp-zh" }
func (a *QianpZH) Name() string { return locales.DictQianp() }

func (a *QianpZH) Supports(term string) bool {
	return hasHan(term)
}

func (a *QianpZH) Lookup(ctx context.Context, term string) (Result, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return Result{}, ErrNotFound
	}
	target := strings.TrimRight(a.baseURL, "/") + "/zi/" + url.PathEscape(term)
	body, err := a.fetchPage(ctx, target)
	if err != nil {
		return Result{}, err
	}
	result, err := parseQianpHTML(string(body))
	if err != nil {
		return Result{}, err
	}
	result.AudioURL = speechURL(chineseSpeechLanguage, term)
	result = normalizeResult(term, result)
	if len(result.Definitions) == 0 {
		return Result{}, errors.New("qianp: no definitions")
	}
	return result, nil
}

func (a *QianpZH) fetchPage(ctx context.Context, target string) ([]byte, error) {
	var cookies []*http.Cookie
	for attempt := 0; attempt < 3; attempt++ {
		res, err := fetchRequest(ctx, a.client, target, "text/html", cookies...)
		if err != nil {
			return nil, err
		}
		if res.header.Get("Bot") != "retry" && !strings.Contains(string(res.body), "eval(function(p,a,c,k,e,d)") {
			return res.body, nil
		}
		token, secret := "", ""
		for _, c := range res.cookies {
			switch c.Name {
			case "token":
				token = c.Value
			case "secret":
				secret = c.Value
			}
		}
		n, err := strconv.Atoi(secret)
		if token == "" || err != nil {
			return nil, errors.New("qianp: invalid bot challenge")
		}
		cookies = []*http.Cookie{
			{Name: "t", Value: token},
			{Name: "r", Value: strconv.Itoa(n - 100)},
		}
	}
	return nil, errors.New("qianp: bot challenge was not accepted")
}

func parseQianpHTML(page string) (Result, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return Result{}, fmt.Errorf("qianp: parse HTML: %w", err)
	}
	entry := findElement(doc, func(n *html.Node) bool {
		if n.Type != html.ElementNode || !hasClass(n, "mcon") || !hasClass(n, "noi") {
			return false
		}
		hasBasic := findElement(n, func(c *html.Node) bool {
			return c.Type == html.ElementNode && c.Data == "h2" && nodeText(c) == "基本解释"
		}) != nil
		return hasBasic
	})
	if entry == nil {
		return Result{}, ErrNotFound
	}
	result := Result{Phonetic: extractQianpPinyin(entry)}
	walkElements(entry, func(n *html.Node) {
		if n.Data != "p" || !hasClass(n, "indent") {
			return
		}
		if meaning := cleanQianpMeaning(nodeText(n)); meaning != "" {
			result.Definitions = append(result.Definitions, Definition{Meaning: meaning})
		}
	})
	if len(result.Definitions) == 0 {
		return Result{}, errors.New("qianp: entry has no definitions")
	}
	return result, nil
}

func extractQianpPinyin(entry *html.Node) string {
	info := findElement(entry, func(n *html.Node) bool {
		return n.Type == html.ElementNode && hasClass(n, "l250")
	})
	if info == nil {
		return ""
	}
	var pinyins []string
	reading := false
	for c := info.FirstChild; c != nil; c = c.NextSibling {
		if c.Type != html.ElementNode {
			continue
		}
		if hasClass(c, "attr_name") {
			reading = strings.TrimSpace(nodeText(c)) == "拼音"
			continue
		}
		if reading && hasClass(c, "mr") {
			for _, pinyin := range strings.Fields(nodeText(c)) {
				pinyins = appendUnique(pinyins, pinyin)
			}
			reading = false
		}
	}
	return strings.Join(pinyins, ", ")
}

func cleanQianpMeaning(raw string) string {
	s := strings.TrimSpace(raw)
	s = strings.TrimLeftFunc(s, func(r rune) bool { return r >= 0x2460 && r <= 0x24FF })
	return strings.TrimSpace(s)
}
