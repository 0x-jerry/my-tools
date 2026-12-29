package link

import (
	"net/url"
	"strings"

	"my-tools/tools/llm/model"
)

type Request struct {
	Agent string
	Text  string
}

func Parse(query url.Values) (Request, bool) {
	agent := model.NormalizeAgent(query.Get("agent"))
	if !model.ValidAgent(agent) {
		return Request{}, false
	}
	return Request{Agent: agent, Text: query.Get("text")}, true
}

func AgentURL(agent, text string) string {
	q := url.Values{}
	q.Set("agent", model.NormalizeAgent(agent))
	if text != "" {
		q.Set("text", text)
	}
	return "mytools://tool/llm?" + q.Encode()
}

func Blank(text string) bool {
	return strings.TrimSpace(text) == ""
}
