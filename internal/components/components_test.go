package components

import (
	"sync/atomic"
	"testing"

	"github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

func TestThemesShareMetricsAndDifferInPalette(t *testing.T) {
	defs := Themes()
	if len(defs) != 3 || defs[0].ID != ThemeIDLight || defs[1].ID != ThemeIDBeige || defs[2].ID != ThemeIDDark {
		t.Fatalf("themes = %+v", defs)
	}
	light, beige, dark := LightTheme(), BeigeTheme(), DarkTheme()
	if light.Dark || beige.Dark || !dark.Dark {
		t.Fatalf("Dark flags: light=%v beige=%v dark=%v", light.Dark, beige.Dark, dark.Dark)
	}
	if light.Background == dark.Background || light.Text == dark.Text || light.Surface == dark.Surface {
		t.Fatal("light and dark palettes should differ")
	}
	if beige.Background == light.Background || beige.Surface == light.Surface || beige.Text == light.Text {
		t.Fatal("beige palette should differ from light")
	}
	for name, other := range map[string]*ui.Theme{"beige": beige, "dark": dark} {
		if light.Radius != other.Radius || light.Spacing != other.Spacing || light.FontSize != other.FontSize {
			t.Fatalf("metrics differ: light=(%v,%v,%v) %s=(%v,%v,%v)",
				light.Radius, light.Spacing, light.FontSize, name, other.Radius, other.Spacing, other.FontSize)
		}
	}
}

type testItem struct {
	ID   int64
	Name string
}

func TestComponentsRenderAndInteractInThemes(t *testing.T) {
	for _, tc := range []struct {
		name  string
		theme *ui.Theme
	}{
		{"light", LightTheme()},
		{"beige", BeigeTheme()},
		{"dark", DarkTheme()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			text := ui.NewSignal("")
			choice := ui.NewSignal("a")
			items := ui.NewSignalFunc([]testItem{{1, "第一项"}, {2, "第二项"}}, nil)
			selected := ui.NewSignal[int64](1)
			var clicks [4]atomic.Int32
			var inputChanges, selectChanges, activations atomic.Int32
			var activated atomic.Int64

			view := func() {
				ui.Themed(tc.theme).Style(
					style.Width(style.Fill),
					style.Height(style.Fill),
				).Children(func() {
					Screen(func() {
						Column(Layout{Fill: true, Grow: true, Padding: SpaceLarge, Gap: SpaceMedium}, func() {
							Text("标题", TextTitle)
							Text("说明", TextCaption)
							Text("错误提示", TextError)
							Field(FieldProps{
								Label: "姓名",
								Children: func() {
									TextInput(TextInputProps{
										Value:       text,
										Label:       "姓名输入框",
										Placeholder: "请输入",
										OnChange:    func() { inputChanges.Add(1) },
									})
								},
							})
							Select(SelectProps{
								Value:   choice,
								Label:   "选择来源",
								Options: []string{"a", "b"},
								Name:    func(v string) string { return "名称" + v },
								OnChange: func() {
									selectChanges.Add(1)
								},
							})
							Row(Layout{Fill: true, Gap: SpaceSmall}, func() {
								Button(ButtonProps{Label: "主要", Variant: ButtonPrimary, OnClick: func() { clicks[0].Add(1) }})
								Button(ButtonProps{Label: "次要", Variant: ButtonSecondary, OnClick: func() { clicks[1].Add(1) }})
								Button(ButtonProps{Label: "危险", Variant: ButtonDanger, OnClick: func() { clicks[2].Add(1) }})
								Button(ButtonProps{Label: "幽灵", Variant: ButtonGhost, OnClick: func() { clicks[3].Add(1) }})
								Button(ButtonProps{
									Label:    "禁用",
									Variant:  ButtonSecondary,
									Disabled: func() bool { return true },
									OnClick:  func() { t.Error("disabled button clicked") },
								})
							})
							Alert("提示", AlertInfo)
							Card(func() {
								Text("卡片正文", TextBody)
							})
							List(ListProps[testItem, int64]{
								Items:    items.Get,
								Key:      func(i testItem) int64 { return i.ID },
								Selected: selected,
								Label:    "词条列表",
								Row: func(i testItem, _ ui.ListRow) {
									Text(i.Name, TextBody)
								},
								OnActivate: func(i testItem) {
									activations.Add(1)
									activated.Store(i.ID)
								},
								EmptyText: "空列表",
							})
						})
					})
				})
			}

			tt := ui.NewTester(view, 900, 1200)
			for _, want := range []string{"标题", "说明", "错误提示", "卡片正文", "提示", "第一项", "第二项"} {
				if !tt.HasText(want) {
					t.Fatalf("missing text %q; texts=%v", want, tt.Texts())
				}
			}
			if err := tt.Click("主要"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("次要"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("危险"); err != nil {
				t.Fatal(err)
			}
			if err := tt.Click("幽灵"); err != nil {
				t.Fatal(err)
			}
			for i := range clicks {
				if clicks[i].Load() != 1 {
					t.Fatalf("button %d clicks = %d", i, clicks[i].Load())
				}
			}
			_ = tt.Click("禁用")

			if err := tt.Focus("姓名输入框"); err != nil {
				t.Fatal(err)
			}
			tt.Type("张三")
			if text.Get() != "张三" || inputChanges.Load() == 0 {
				t.Fatalf("text=%q changes=%d", text.Get(), inputChanges.Load())
			}

			if err := tt.Click("选择来源"); err != nil {
				t.Fatalf("click select: %v", err)
			}
			if err := tt.Click("名称b"); err != nil {
				t.Fatalf("choose option: %v menus=%v texts=%v", err, tt.Menu(), tt.Texts())
			}
			if choice.Get() != "b" || selectChanges.Load() == 0 {
				t.Fatalf("choice=%q changes=%d", choice.Get(), selectChanges.Load())
			}

			if err := tt.Click("第二项"); err != nil {
				r, ok := tt.Find("第二项")
				t.Fatalf("%v rect=%+v ok=%v texts=%v", err, r, ok, tt.Texts())
			}
			if selected.Get() != 2 {
				t.Fatalf("selected = %d", selected.Get())
			}
			if err := tt.Focus("词条列表"); err != nil {
				t.Fatal(err)
			}
			tt.Key(0, ui.KeyEnter)
			if activations.Load() == 0 || activated.Load() != 2 {
				t.Fatalf("activations=%d activated=%d", activations.Load(), activated.Load())
			}
		})
	}
}

func TestListEmptyStateAndDisabledButton(t *testing.T) {
	items := ui.NewSignalFunc([]testItem{}, nil)
	view := func() {
		ui.Themed(LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Screen(func() {
				Column(Layout{Fill: true, Grow: true, Padding: SpaceLarge, Gap: SpaceMedium}, func() {
					List(ListProps[testItem, int64]{
						Items:     items.Get,
						Key:       func(i testItem) int64 { return i.ID },
						Selected:  ui.NewSignal[int64](0),
						Label:     "空列表",
						Row:       func(i testItem, _ ui.ListRow) { Text(i.Name, TextBody) },
						EmptyText: "还没有内容",
					})
					Button(ButtonProps{Label: "禁用按钮", Disabled: func() bool { return true }, OnClick: func() { t.Error("clicked") }})
				})
			})
		})
	}
	tt := ui.NewTester(view, 500, 400)
	if !tt.HasText("还没有内容") {
		t.Fatalf("empty text missing: %v", tt.Texts())
	}
	_ = tt.Click("禁用按钮")
}

func TestVisualComponentsRenderAndNavigate(t *testing.T) {
	var clicks atomic.Int32
	path := ui.NewSignal("/")
	view := func() {
		ui.Themed(LightTheme()).Style(style.Width(style.Fill), style.Height(style.Fill)).Children(func() {
			Screen(func() {
				Sidebar(SidebarProps{
					Header: func() { Brand("My Tools") },
					Items: []NavItemProps{
						{
							Label:    "首页",
							Glyph:    "⌂",
							Selected: func() bool { return path.Get() == "/" },
							OnClick:  func() { clicks.Add(1); path.Set("/") },
						},
						{
							Label:    "生词本",
							Glyph:    "Aa",
							Selected: func() bool { return path.Get() == "/vocab" },
							OnClick:  func() { clicks.Add(1); path.Set("/vocab") },
						},
					},
				})
				Column(Layout{Fill: true, Grow: true, Padding: SpaceLarge, Gap: SpaceMedium}, func() {
					PageHeader(PageHeaderProps{Title: "你的本机工具箱", Subtitle: "选择下面的工具开始使用。"})
					Row(Layout{Gap: SpaceSmall}, func() {
						GlyphBadge("Aa", 40)
						Badge("内置", BadgeAccent)
						Badge("已保存", BadgeSuccess)
					})
					Panel(func() {
						Text("释义", TextOverline)
						Quote("An apple a day.")
					})
					EmptyState(EmptyStateProps{Glyph: "Aa", Title: "准备查询", Message: "输入单词后会自动查询。"})
				})
			})
		})
	}
	tt := ui.NewTester(view, 960, 720)
	for _, want := range []string{"My Tools", "首页", "生词本", "你的本机工具箱", "内置", "已保存", "An apple a day.", "准备查询", "输入单词后会自动查询。"} {
		if !tt.HasText(want) {
			t.Fatalf("missing text %q; texts=%v", want, tt.Texts())
		}
	}
	if err := tt.Click("生词本"); err != nil {
		t.Fatal(err)
	}
	if clicks.Load() != 1 || path.Get() != "/vocab" {
		t.Fatalf("clicks=%d path=%q", clicks.Load(), path.Get())
	}
}
