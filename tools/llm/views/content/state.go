package content

import (
	"time"

	"github.com/egoist/mygo/ui"

	"my-tools/internal/tool"
	"my-tools/tools/llm/controller"
	"my-tools/tools/llm/locales"
	"my-tools/tools/llm/model"
)

const sidePanelWidth float32 = 310

type state struct {
	ctrl       *controller.Controller
	host       tool.Host
	openWindow func()
	c          *ui.Context
	m          locales.Messages

	page      pageState
	chats     chatsState
	prompts   promptsState
	providers providersState
}

type pageState struct {
	tab        *ui.Signal[string]
	notice     *ui.Signal[controller.Notice]
	mainChatID int64
	lastNav    int
}

type chatsState struct {
	list        *ui.Signal[[]model.Chat]
	rev         *ui.Signal[int]
	hasMore     *ui.Signal[bool]
	active      *ui.Signal[model.Chat]
	search      *ui.Signal[string]
	renaming    *ui.Signal[bool]
	renameID    *ui.Signal[int64]
	renameTxt   *ui.Signal[string]
	newChatOpen *ui.Signal[bool]
	newPrompt   *ui.Signal[string]
	scroll      *ui.ScrollState
	loadingMore bool
}

type promptsState struct {
	list        *ui.Signal[[]model.Prompt]
	draftKey    string
	draftOn     *ui.Signal[bool]
	draftID     *ui.Signal[int64]
	name        *ui.Signal[string]
	instruction *ui.Signal[string]
	provider    *ui.Signal[string]
	model       *ui.Signal[string]
	thinking    *ui.Signal[string]
	err         *ui.Signal[string]
	saved       *ui.Signal[bool]
	savedSeq    int
	models      *ui.Signal[[]string]
	modelsBusy  *ui.Signal[bool]
	modelsError *ui.Signal[string]
}

type providersState struct {
	list        *ui.Signal[[]model.Provider]
	draftKey    string
	draftOn     *ui.Signal[bool]
	draftID     *ui.Signal[int64]
	name        *ui.Signal[string]
	base        *ui.Signal[string]
	key         *ui.Signal[string]
	keyVisible  *ui.Signal[bool]
	model       *ui.Signal[string]
	thinking    *ui.Signal[string]
	err         *ui.Signal[string]
	saved       *ui.Signal[bool]
	savedSeq    int
	models      *ui.Signal[[]string]
	modelsBusy  *ui.Signal[bool]
	modelsError *ui.Signal[string]
}

func (st *state) flashSaved(sig *ui.Signal[bool], seq *int) {
	*seq++
	token := *seq
	sig.Set(true)
	c := st.c
	time.AfterFunc(2*time.Second, func() {
		c.Post(func() {
			if *seq == token {
				sig.Set(false)
			}
		})
	})
}
