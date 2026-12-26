package about

import (
	"github.com/egoist/mygo/ui"

	"my-tools/internal/components"
)

// PageProps describes what the about page shows and the actions it runs.
type PageProps struct {
	Version         string
	OnCheckUpdates  func()
	OnOpenLogFolder func()
}

// Page renders the about page.
func Page(p PageProps) {
	version := p.Version
	if version == "" {
		version = "开发版本"
	}
	licenseOpen := ui.NewSignal(false)
	noticesOpen := ui.NewSignal(false)
	components.PageScroll(func() {
		components.PageHeader(components.PageHeaderProps{
			Title:    "关于",
			Subtitle: "应用信息、许可证与诊断日志。",
		})
		components.Column(components.Layout{
			FillWidth: true,
			Gap:       components.SpaceMedium,
		}, func() {
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 14,
				}, func() {
					components.BrandMark(56)
					components.Column(components.Layout{
						GapPX: 5,
						Grow:  true,
					}, func() {
						components.Text("My Tools", components.TextTitle)
						components.Badge("版本 "+version, components.BadgeNeutral)
					})
				})
				components.Divider()
				components.Text("本地桌面工具集，所有数据都保存在这台电脑上，无需账号，也不依赖云同步。", components.TextMuted)
			})
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 12,
				}, func() {
					components.Icon(components.RotateIcon(), 40)
					components.Column(components.Layout{GapPX: 4, Grow: true}, func() {
						components.Text("软件更新", components.TextHeading)
						components.Text("检查是否有新版本可用。发现新版本后可以直接在应用内下载并安装。", components.TextMuted)
					})
					components.Button(components.ButtonProps{
						Label:   "检查更新",
						Variant: components.ButtonPrimary,
						Icon:    components.RotateIcon(),
						OnClick: p.OnCheckUpdates,
					})
				})
			})
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 12,
				}, func() {
					components.Icon(components.DocumentIcon(), 40)
					components.Column(components.Layout{GapPX: 4, Grow: true}, func() {
						components.Text("许可证", components.TextHeading)
						components.Text("My Tools 以 MIT 许可证发布。", components.TextMuted)
					})
					components.Button(components.ButtonProps{
						Label:   "查看许可证",
						Variant: components.ButtonSecondary,
						OnClick: func() { licenseOpen.Set(!licenseOpen.Peek()) },
					})
				})
				ui.Show(licenseOpen.Get, func() {
					components.Panel(func() {
						components.Text("MIT License", components.TextMuted)
						components.Text("Copyright (c) 2026 Jerry", components.TextMuted)
						components.Text("Permission is hereby granted, free of charge, to any person obtaining a copy of this software and associated documentation files (the \"Software\"), to deal in the Software without restriction, including without limitation the rights to use, copy, modify, merge, publish, distribute, sublicense, and/or sell copies of the Software, and to permit persons to whom the Software is furnished to do so, subject to the following conditions:", components.TextMuted)
						components.Text("The above copyright notice and this permission notice shall be included in all copies or substantial portions of the Software.", components.TextMuted)
						components.Text("THE SOFTWARE IS PROVIDED \"AS IS\", WITHOUT WARRANTY OF ANY KIND, EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT. IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM, DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT, TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.", components.TextMuted)
					})
				})
			})
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 12,
				}, func() {
					components.Icon(components.DocumentIcon(), 40)
					components.Column(components.Layout{GapPX: 4, Grow: true}, func() {
						components.Text("第三方组件", components.TextHeading)
						components.Text("列出应用使用的主要开源组件及其许可证。", components.TextMuted)
					})
					components.Button(components.ButtonProps{
						Label:   "查看组件",
						Variant: components.ButtonSecondary,
						OnClick: func() { noticesOpen.Set(!noticesOpen.Peek()) },
					})
				})
				ui.Show(noticesOpen.Get, func() {
					components.Panel(func() {
						components.Text("MyGo — MIT 许可证", components.TextMuted)
						components.Text("modernc.org/sqlite — BSD-3-Clause（内含 SQLite，公有领域）", components.TextMuted)
						components.Text("golang.org/x/net — BSD-3-Clause", components.TextMuted)
						components.Text("go-mp3 — MIT 许可证", components.TextMuted)
					})
				})
			})
			components.Card(func() {
				components.Row(components.Layout{
					Fill:  true,
					Gap:   components.SpaceMedium,
					GapPX: 12,
				}, func() {
					components.Icon(components.DatabaseIcon(), 40)
					components.Column(components.Layout{GapPX: 4, Grow: true}, func() {
						components.Text("日志", components.TextHeading)
						components.Text("诊断日志保存在这台电脑上，不包含密码或其他敏感信息。反馈问题时可以附上日志；公开发布前请先检查其中的路径和用户名。", components.TextMuted)
					})
					components.Button(components.ButtonProps{
						Label:   "打开日志文件夹",
						Variant: components.ButtonSecondary,
						OnClick: p.OnOpenLogFolder,
					})
				})
			})
		})
	})
}
