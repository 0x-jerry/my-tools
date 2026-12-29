package link

import (
	"net/url"
	"strings"
	"testing"
)

func TestParseAndAgentURLRoundTrip(t *testing.T) {
	raw := AgentURL(" Explain ", "中文 & 换行\n第二行")
	if !strings.HasPrefix(raw, "mytools://tool/llm?") {
		t.Fatalf("raw = %s", raw)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	req, ok := Parse(u.Query())
	if !ok || req.Agent != "explain" || req.Text != "中文 & 换行\n第二行" {
		t.Fatalf("req=%+v ok=%v", req, ok)
	}
}

func TestParseRejectsMissingAndInvalidAgent(t *testing.T) {
	for _, q := range []url.Values{{}, {"agent": {""}}, {"agent": {"Bad Agent"}}, {"agent": {"-bad"}}} {
		if _, ok := Parse(q); ok {
			t.Fatalf("accepted %v", q)
		}
	}
	req, ok := Parse(url.Values{"agent": {"Explain"}, "text": {""}})
	if !ok || req.Agent != "explain" || req.Text != "" {
		t.Fatalf("req=%+v ok=%v", req, ok)
	}
}
