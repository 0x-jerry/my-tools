package cambridge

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

const entryPath = "/zhs/%E8%AF%8D%E5%85%B8/%E8%8B%B1%E8%AF%AD-%E6%B1%89%E8%AF%AD-%E7%AE%80%E4%BD%93/"

// Cambridge implements the English-Chinese adapter backed by
// dictionary.cambridge.org.
type Cambridge struct {
	client  *http.Client
	baseURL string
}

// New returns the English-Chinese Cambridge adapter.
func New(client *http.Client) *Cambridge {
	if client == nil {
		client = http.DefaultClient
	}
	return &Cambridge{client: client, baseURL: "https://dictionary.cambridge.org"}
}

func (a *Cambridge) ID() string             { return "cambridge-en-zh" }
func (a *Cambridge) Name() string           { return locales.DictCambridge() }
func (a *Cambridge) SourceLanguage() string { return dictionary.LanguageEnglish }
func (a *Cambridge) TargetLanguage() string { return dictionary.LanguageChinese }

func (a *Cambridge) Supports(fromLang, toLang string) bool {
	return fromLang == dictionary.LanguageEnglish && toLang == dictionary.LanguageChinese
}

func (a *Cambridge) entryURL(term string) string {
	return strings.TrimRight(a.baseURL, "/") + entryPath + url.PathEscape(term)
}

func (a *Cambridge) SourceURL(term string) string {
	term = strings.TrimSpace(term)
	if term == "" {
		return ""
	}
	return a.entryURL(term)
}

func (a *Cambridge) Lookup(ctx context.Context, term string) (dictionary.Result, error) {
	term = strings.TrimSpace(term)
	if term == "" {
		return dictionary.Result{}, dictionary.ErrNotFound
	}
	body, err := dictionary.Fetch(ctx, a.client, a.entryURL(term), "text/html")
	if err != nil {
		return dictionary.Result{}, err
	}
	result, err := parseHTML(string(body))
	if err != nil {
		return dictionary.Result{}, err
	}
	result = dictionary.NormalizeResult(term, result)
	if len(result.Definitions) == 0 {
		return dictionary.Result{}, errors.New("cambridge: entry has no definitions")
	}
	return result, nil
}

func parseHTML(page string) (dictionary.Result, error) {
	doc, err := html.Parse(strings.NewReader(page))
	if err != nil {
		return dictionary.Result{}, fmt.Errorf("cambridge: parse HTML: %w", err)
	}
	entryBody := dictionary.FindElement(doc, func(n *html.Node) bool {
		return n.Type == html.ElementNode && dictionary.HasClass(n, "entry-body")
	})
	if entryBody == nil {
		return dictionary.Result{}, dictionary.ErrNotFound
	}
	var result dictionary.Result
	blocks := 0
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			if c.Type != html.ElementNode {
				continue
			}
			if dictionary.HasClass(c, "entry-body__el") {
				blocks++
				parseEntryBlock(c, &result)
				continue
			}
			walk(c)
		}
	}
	walk(entryBody)
	if blocks == 0 {
		parseEntryBlock(entryBody, &result)
	}
	if len(result.Definitions) == 0 {
		return dictionary.Result{}, errors.New("cambridge: entry has no definitions")
	}
	return result, nil
}

func parseEntryBlock(block *html.Node, result *dictionary.Result) {
	pos := ""
	if p := dictionary.FindElement(block, func(n *html.Node) bool {
		return n.Type == html.ElementNode && dictionary.HasClass(n, "pos")
	}); p != nil {
		pos = dictionary.NodeText(p)
	}
	if result.Phonetic == "" {
		if ipa := dictionary.FindElement(block, func(n *html.Node) bool {
			return n.Type == html.ElementNode && dictionary.HasClass(n, "ipa")
		}); ipa != nil {
			result.Phonetic = dictionary.NodeText(ipa)
		}
	}
	dictionary.WalkElements(block, func(n *html.Node) {
		if !dictionary.HasClass(n, "def-block") {
			return
		}
		meaning := ""
		if body := dictionary.FindElement(n, func(c *html.Node) bool {
			return c.Type == html.ElementNode && dictionary.HasClass(c, "def-body")
		}); body != nil {
			if trans := dictionary.FindElement(body, func(c *html.Node) bool {
				return c.Type == html.ElementNode && dictionary.HasClass(c, "trans") && !inExample(c)
			}); trans != nil {
				meaning = dictionary.NodeText(trans)
			}
		}
		if meaning == "" {
			if def := dictionary.FindElement(n, func(c *html.Node) bool {
				return c.Type == html.ElementNode && dictionary.HasClass(c, "def")
			}); def != nil {
				meaning = dictionary.NodeText(def)
			}
		}
		if meaning != "" {
			result.Definitions = append(result.Definitions, dictionary.Definition{
				PartOfSpeech: pos,
				Meaning:      meaning,
			})
		}
	})
	dictionary.WalkElements(block, func(n *html.Node) {
		if !dictionary.HasClass(n, "eg") {
			return
		}
		if example := dictionary.NodeText(n); example != "" {
			result.Examples = append(result.Examples, example)
		}
	})
}

func inExample(n *html.Node) bool {
	for p := n.Parent; p != nil; p = p.Parent {
		if dictionary.HasClass(p, "examp") {
			return true
		}
		if dictionary.HasClass(p, "def-block") {
			return false
		}
	}
	return false
}
