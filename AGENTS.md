# AGENTS.md

This repository is a Go desktop app built with MyGo (`github.com/egoist/mygo` v1.0.0-beta.17) and pure-Go SQLite (`modernc.org/sqlite`). `CGO_ENABLED=0` must keep working. Communicate with the user in Chinese.

`README.md` is product-facing only; keep all technical notes here.

## Commands

Run checks and fixes only on changed Go files/packages while iterating to save time; find them with `git status --short` and `git diff --name-only`. Use `./...` or all tracked Go files only for final verification or broad cross-cutting changes.

```sh
go tool mygo doctor
go tool mygo dev

go tool mygo generate                      # regenerate root locales/catalog_gen.go
go tool mygo generate ./tools/vocab  # regenerate a tool's locale accessors

# changed packages (replace with the package(s) you changed)
go test ./tools/vocab/controller
CGO_ENABLED=0 go test ./tools/vocab/controller
go vet ./tools/vocab/controller
go fix ./tools/vocab/controller
go fix -diff ./tools/vocab/controller

# changed files (gopls takes files explicitly)
gopls check tools/vocab/controller/controller.go

# full repo: final verification or broad changes only
go fix ./...
go fix -diff ./...
go build ./...
go test ./...
CGO_ENABLED=0 go test ./...
CGO_ENABLED=0 go build ./...
go vet ./...
gopls check $(git ls-files '*.go')   # pass files explicitly; `gopls check ./...` fails on Windows directory paths

go tool mygo build   # output directory: build/
```

Requires Go 1.27+ (currently 1.27.4). Do not use `python` in this environment (use perl/sed/awk/node if needed).

## Layout

```text
main.go                          registry wiring, lazy DB, window, lifecycle
mygo.json                        app name, identifier, version, build output
internal/database/                 SQLite connection and migration loader
internal/database/migrations/      migrations named <owner>_<4-digit>_<desc>.sql
internal/audio/                  remote audio download/decode, system speech (SAPI)
internal/desktop/                console detach, Chromium native messaging host, hidden app launch
internal/tool/                   tool.Definition, Registry, Controller, Env
tools/all.go            built-in tool list
tools/vocab/            vocab tool definition and dictionary wiring
tools/vocab/controller/ vocab controller, model, store, filters, settings model, tests
tools/vocab/dictionary/ Adapter interface, registry, HTTP helpers, adapters
tools/vocab/views/content/  vocab page UI and page tests
tools/vocab/views/tray/     vocab quick-add tray panel and tests
tools/selection-toolbar/    selection toolbar tool: controller, selection hooks, views, locales
tools/vocab/views/setting/  vocab settings UI and tests
tools/vocab/locales/        vocab-owned ARB catalogs and generated accessors
tools/vocab/mygo.json   nested MyGo config for tool locale generation
internal/components/             only place for styling, themes and reusable controls
internal/components/<name>/      per-component subpackages; barrel in components.go
internal/controller/settings/    settings model, store, controller
internal/controller/shell/       shell lifecycle, routing, tool host, tray controller
internal/views/                  shell-owned pages (home, settings, about, tray)
internal/views/shell/            main window frame, sidebar, page composition, confirm dialog
internal/views/appearance/       applies saved theme and language to MyGo
```

## Architecture rules

- `internal/components` is the only source of styles/theming (light/dark, follows system preference). Pages must not import `github.com/egoist/mygo/style` or hand-style elements; add/reuse components instead.
- UI code belongs only in `internal/components`, `internal/views`, and tool UI packages under `tools/<id>/views/`. Non-UI packages (`internal/tool`, `internal/controller/settings`, `internal/database`, `tools/*` outside `views`, `internal/audio`) must not import MyGo UI/style packages, `components`, `controller/shell`, or `views`. Tool UI packages may use UI packages and components, but must not import `controller/shell`, `views`, `database`, SQL, HTTP, or dictionary internals.
- `internal/views` composes pages, routes, and forwards events. `internal/controller/shell` owns shell lifecycle, routing, the tool host, and tray state. Neither may contain SQL, HTTP lookups, migrations, validation, or save-eligibility rules, and they must not import `database/sql`, `net/http`, `internal/database`, or any `tools/...` package, including in tests. The shell obtains tool metadata and views only through `tool.Registry`/`tool.Definition`. `internal/controller/shell/architecture_test.go` enforces these boundaries by scanning production and app UI test imports.
- Closing the main window to the tray hides and destroys it; the shell recreates the hidden window on demand from `SetWindowFactory`, and `Activate`, tray clicks, and open-tool calls show it. Leaving a tool page unloads its clean foreground controller through `Shell.ReleaseTool`; dirty controllers stay loaded, and tools with `Activate` stay activated for the session. Destroying the main window unloads all clean foreground tools.
- Controllers are the only place that answers "can this preview be saved" and "will this lose unsaved changes". Controllers do not depend on MyGo. Async lookup completion posts back to the UI goroutine via `Context.Post` and unregisters callbacks in `ui.OnCleanup`.
- Each tool owns its UI, entrypoints, and settings through `tool.Definition`: `Icon` (resolved generically by `components.IconByName`), `ContentView(ctrl, host)`, `SettingView(ctrl)`, `TrayView(host)`, `DeepLink` (tool-owned query parsing/handling), `ToolbarActions` (one function from controller to toolbar commands with localized name/description and a handler; called with nil while the tool is unloaded so static actions may ignore it and dynamic actions return nil until loaded; `Registry.Actions`/`InvokeAction` never load tools for it), `Settings` (persisted JSON validation), and optional `Activate` for background resources started once at launch and stopped by the returned function. The shell only routes to these callbacks, collects enabled tools' `SettingView` sections, composes enabled `TrayView` sections, and stores raw settings under `toolSettings.<id>` via `appsettings.Controller.ToolSettings`/`SetToolSettings`; `selection-toolbar` stores its trigger settings there and its toolbar items in SQLite.
- `tool.Host` is the shell capability surface passed to tools: `Confirm`, `OpenTool` (foreground, dirty-leave confirm, lazy load, queue latest action per tool while a confirm is open), `Activate`, `CloseTray`, `Audio`, `OpenLink` (validated `mytools://tool/...` dispatch returning whether the target handled it), `OpenExternal` (validated non-internal URL opened by the system handler), `ActionCatalog` (system and enabled-tool toolbar actions, invoke by namespaced ID), and `Settings`. Tool controls may implement `tool.Closer` for resource release and `tool.LeaveConfirmer` for tool-owned unsaved-leave prompts. Toolbar action handlers receive the selected text and button config and return an error on failure.
- `tool.Registry` owns load/unload state and enabled tool actions: `Load`, `Unload`, `SetEnabled`, `Enabled`, `DispatchLink`, `Actions`, `InvokeAction`, and `Close`. Toolbar action IDs are `tool/<tool-id>/<action-id>`; system actions use `system/<id>`. Only enabled tools contribute or run actions, and listing them never opens the tool. Shell initializes enabled state from settings at startup, never changes it during the session, and closes all controllers at shutdown. Settings `DisabledTools` defaults to empty (all enabled); changes take effect on the next launch. The system settings page has a tool enable card and labels the next-launch behavior.
- Tool metadata and messages are owned by the tool. Tool code (including views) imports its own `tools/<id>/locales`, never the root `my-tools/locales`; root locales hold only shared shell/component messages. Each tool has a nested `mygo.json` with `i18n.dir = "locales"` and generated accessors (`go tool mygo generate ./tools/<id>`). `components.CurrentLocale()` is the single current-language resolver; views use `locales.In(components.CurrentLocale())`.
- `internal/controller/shell/shell.go`: `shell.New(registry, env)` has no confirm argument; the shell owns the themed confirm dialog (`confirmOpen`, `showConfirm`, `confirmed`). The shell adapts `tool.ConfirmRequest`/`tool.ConfirmHandler` to `components.ConfirmRequest`/`components.ConfirmHandler`; `ConfirmHandler` is asynchronous: `func(ConfirmRequest, func())`.

## UI conventions

- Control labels must be globally unique; tests target accessible labels.
- Reactive reads: use `.Get()` inside bindings/memos/disabled funcs; use `.Peek()` only in `apply`, `clampPage`, event handlers. Only construct signals with initial state; never call `apply()` in a component body.
- `style.LineHeight(x)` is a multiplier of `FontSize`, not pixels. Convert pixel line heights with `px/10`.
- Keep styles inside `internal/components`; theme tokens live in `internal/components/theme`.
- Window is 1200x820 min 1200x700, title bar height 40.
- Confirm dialog: `internal/components/confirm/confirm.go`; replace native confirms through the shell's dialog. Tool views receive `tool.ConfirmHandler`; shell-owned code uses `components.ConfirmHandler`.
- Themes: each selectable palette is one file in `internal/components/theme` with an `ID` and a `Theme() *ui.Theme`; `theme.go` holds the registry/installer. `system` follows MyGo's appearance source; the light and dark palettes are selected independently as a pair, and an optional custom accent overrides the desktop accent. Tests touching the global selection must reset it to light/dark defaults with no custom accent.
- Window content wrappers (`ui.View(func() { components.Install(ui.Current()); content() })` in floating-window platforms) own the single `components.Install` call; views rendered inside them must not call `components.Install` again. Each install creates theme watchers/effects that call `SetThemes`; two installers in one window fight over theme changes and panic with `reactive: effects keep waking each other`.
- Pronounce button is inline (`AlignSelf(Start)`), height 24.
- Icons live in `internal/components/icons/` using Lucide SVG paths (24x24, stroke-width 2), one icon per file (`home.go`, `book.go`, ...). Shared `strokeIcon`/`IconElement` helpers stay in `icons.go`; custom app icon in `app_icon.go`.

## Data and migrations

- Database file: MyGo user data dir `my-tools.db`; opened lazily on first tool page open or when an enabled background tool such as `selection-toolbar` activates at launch. Single connection (`SetMaxOpenConns(1)`), foreign keys, WAL, `busy_timeout`, `synchronous=NORMAL`.
- Migrations live in `internal/database/migrations/` named `<owner>_<0001>_<desc>.sql`, embedded with `go:embed`, grouped by owner, loaded in version order.
- Versions must be contiguous from `0001`; never edit published migrations or reuse versions. Each version runs in its own transaction with its `schema_migrations` record; forward-only, no down migrations/backup.
- `internal/database/migrations.go` passes each full migration file body to `ExecContext`; no one-statement-per-file rule.
- Tool owner is passed to `database.Migrate(ctx, db, "<owner>")`.
- Vocab saves a snapshot on confirm: term, phonetic, audio_url, definitions_json, examples_json, adapter_id, timestamps. Re-querying does not mutate saved entries until the user confirms update.
- Vocab search uses SQLite `LIKE` substring matching with `%`/`_` escaped; filters cover term, phonetic, meanings, and date. The controller stores only one page of `EntrySummary` rows (10 default, page sizes 10/20/50) with SQL `COUNT`, `LIMIT`/`OFFSET`, distinct local creation dates, and filtered previous/next neighbors; selection loads the full entry through `Store.Get`. Pagination shows all pages up to 7 and otherwise first, last, and a window around the current page with a non-clickable ellipsis. HTML parsing must use `golang.org/x/net/html`.

## Data export and import

- The system settings Data card exports a zip containing `settings.json` and a consistent `my-tools.db` snapshot (`VACUUM INTO`).
- Imports are validated and staged before the shell confirm; the staged files replace the live database (and stale WAL/SHM/journal files) after tools and the database close during relaunch. Archives must contain only those two entries and within size limits; imports restart the app.

## Dictionary adapters

`tools/vocab/dictionary` defines `Adapter`: `ID()`, `Name()`, `SourceLanguage()`, `TargetLanguage()`, `Supports(fromLang, toLang)`, `Lookup(ctx, term)`, `SourceURL(term)`. Source and target language values use `en` and `zh-Hans`. Each adapter lives in its own subpackage under `tools/vocab/dictionary/`. Registered in order in `tools/vocab`'s `newDictionaryRegistry()`. `vocab.Tool()` returns the tool definition without creating the registry; `Open` lazily creates the `http.Client` and registry and closes idle connections through `Controller.Close()`.

- `cambridge-en-zh`: display name `剑桥词典`, parses `dictionary.cambridge.org` English-Chinese HTML.
- `wiktionary-zh`: display name `新华词典`, parses `zd.hwxnet.com` HTML. ID is kept as `wiktionary-zh` for saved-entry compatibility.

The preview source badge has a trailing external-link button that opens the adapter's `SourceURL` for the previewed term in the default browser.

`DefaultFor(fromLang, toLang)` prefers an adapter whose `Supports` matches the pair, then one with the same source language, otherwise the first registered adapter. The vocabulary controller only queries adapters from the enabled dictionaries setting and prefers the configured target language when auto-selecting an adapter; the target language defaults to `system`. Dictionary source options only include enabled adapters whose source language matches the detected term language. Adapters return `ErrNotFound` only for normal "not found" responses; clean/trim/deduplicate/limit results in `NormalizeResult` (max 50 definitions, 50 examples). HTTP helper sets MyTools UA, Accept-Language, 10s timeout, 2 MiB response cap, and maps 404 to `ErrNotFound`.

Audio: HTTP/HTTPS URLs are downloaded (5 MiB cap) and played as a streaming `mygo/audio` player via `OpenStream`; replacing, stopping, or finishing a clip closes the old player and its decoder. `speech://<lang>/<text>` is spoken through Windows SAPI via PowerShell `System.Speech.Synthesis.SpeechSynthesizer`. `FallbackSpeechURL(term)` picks `zh-CN` for Han and `en-US` otherwise. Dictionary results carry no audio URL; the vocab page always shows a pronounce button and speaks the term through `FallbackSpeechURL`.

No lookup cache; offline is not guaranteed. Saved audio URLs may be protocol-relative (`//` normalized to `https:`).

## Selection toolbar

The built-in `selection-toolbar` tool reads selections through Windows hooks in `tools/selection-toolbar/selection/` and shows a floating toolbar near the mouse. Toolbar items live in the SQLite table `selection_toolbar_items` (migration owner `selection-toolbar`); trigger settings live in `toolSettings["selection-toolbar"]` as JSON without items, and no `selection_toolbar_settings` table exists. The tool's `ContentView` edits toolbar items and preview; `SettingView` edits triggers and the clipboard-fallback whitelist (`fallbackWhitelist`, a list of process executable names added from a searchable picker of currently running processes enumerated via Toolhelp32, excluding duplicates and this app). `controller.ConfigStore` combines SQLite items and app settings through one subscription so saves keep the other section and notify the runtime.

Toolbar buttons reference an action instead of storing URLs. Catalog entries are the shell's `system/copy` plus `Definition.ToolbarActions(ctrl)` from enabled tools, such as `tool/vocab/add` and the toolbar's own `tool/selection-toolbar/deeplink`. Items store the action ID, button label, icon, enabled flag, and action config; labels and icons belong to the item, while action names and descriptions come from the provider. The deep-link action stores an external URL template with `{selection}` only in query values, expands it with query escaping, and calls `Host.OpenExternal`; `system/copy` writes the selection through the Shell clipboard. Unavailable actions are preserved in config but omitted from the floating toolbar. Clicks invoke the catalog with the selected text and item config; failures keep the toolbar visible with a localized message. Toolbar item records no longer use link templates; the previous table is archived as `selection_toolbar_items_legacy` and not read.

The runtime creates the toolbar window on first show, destroys it after 30 seconds hidden, and destroys it immediately on stop; the UIA reader worker starts on demand with the first capture, and the low-level mouse hook is installed only while auto-trigger is enabled or the toolbar is visible (uninstalling it when idle). Hidden or stopped toolbars clear the selected text; fallback results dedupe repeated text with a length and SHA-256 digest; drag gestures and consecutive rapid clicks (two or more, including triple/quad clicks) are gated with `SetGesture`. When every reader misses, the Windows worker reports a miss; if `fallbackWhitelist` is non-empty the runtime requires the target window's process executable name (matched case-insensitively, with or without `.exe`; unseen processes fail closed) to be listed, then falls back to sending Ctrl+C to the active target window (captured on miss; refuses another active window or held modifiers, hands focus back from our own toolbar when needed, and shows the fallback toolbar with ShowInactive so the target keeps focus), snapshots and restores the full clipboard via `mygo.Clipboard.Read/Write` using clipboard sequence checks, and aborts if snapshotting fails. All cross-thread triggers are posted back to the UI thread. Disabled tools never activate at startup, so they install no listeners, tray section, or toolbar window. Views under `tools/selection-toolbar/views/` use only `internal/components`; tests inject fake platforms and never touch real hooks, clipboard, or audio.

## Speech input (asr)

- Tool id `asr`, icon `mic`, settings under `toolSettings.asr` as `{"engine":"tinyasr","language":"auto|zh|en","hotkey":"Ctrl+Alt+Space","unload_minutes":5}`; default engine is the first registered adapter (`tinyasr`), default language is `auto` and default idle unload delay is 5 minutes; supported delays are 1/5/10/30 minutes and old settings without the field default to 5; no database tables or migrations. Settings save immediately and runtime changes apply after the current utterance. Settings view only edits language, hotkey and idle unload delay; component management and the engine selector at the top of the tool's content page. Switching engine persists the choice, resets an unsupported language to auto and makes runtime reload with the new adapter.
- Recognition backends use the adapter contract in `tools/asr/adapter`: adapters own asset specs, install layout, engine/session creation and language-code translation; `runtime`, `controller` and `views/content` only use `adapter.Adapter`/`adapter.Engine` and the active `Spec`. Registries are ordered and the first registered factory is the default; the content page shows an engine selector over all registered adapters and `engine` persists the active one. `tinyasr` is the first adapter (`tools/asr/adapter/tinyasr`), including its low-level Wasm binding under `adapter/tinyasr/wasm` and TinyASR-specific UI configuration under `adapter/tinyasr/views` and its own locale catalogs/accessors alongside it under `adapter/tinyasr/locales` (`adapter/tinyasr/mygo.json`); all TinyASR-specific code stays under `adapter/tinyasr/`. Adding another backend means implementing the contract, registering its factory and supplying its UI configuration, without changing runtime/controller/shared views. Shared content/settings views render the adapter-declared asset list (`Spec.Assets`) and use `adapter.UI` for display names. Common HTTPS download, checksum, gzip and atomic-directory primitives live in `tools/asr/assets`.
- TinyASR engine is upstream `web/tinyasr.wasm` (API version 10, single-threaded SIMD128) run by pure-Go `wazero`; only `env.now` is imported and there is no WASI/network access. The module has one linear memory, so all engine calls are serialized. Runtime records 16 kHz mono PCM16 (capped at 120 s, ~3.8 MB) and recognizes through the streaming `tinyasr_session_*` API: once model prep finishes it starts a session and pushes captured chunks live, reporting committed+partial `LiveText` to the overlay; final text comes from `session_finish`. Streaming push runs ~0.8x realtime under wazero here (the unused full-context `tinyasr_file_*` mode was ~10x). Do not re-enable `WithCloseOnContextDone`: it slowed inference about 2.6x. Model, VAD and TinyLID bytes are streamed into Wasm memory buffers and released after load. PCM16 is converted to float32 into a small reusable Wasm write scratch buffer instead of allocating per-chunk byte slices.
- Memory lifecycle: Wasm/model/LID are loaded lazily in a background preparation goroutine started on key-down while capture runs. Every utterance still closes its streaming session, clears the recording buffer/partial text, and schedules an idle timer using `unload_minutes` after no-speech, successful injection, target-changed and injection-error completion; prep/capture/engine errors and asset/config invalidation unload immediately through `unloadEngine`. The idle timer posts through the runtime control channel with a generation guard, keeps the keyboard hook and ready state, and on expiry calls `releaseEngine` without unloading the hook. Until expiry the Wasm runtime and loaded model (or retained LID state) are reused: preparation skips `Load` for the same loaded model and skips `LoadLanguageID` when LID is already loaded; changing the delay while idle reschedules the timer. `wasmEngine.Close` (including idle timeout) calls `debug.FreeOSMemory` because closed wazero linear memories leave hundreds of MB of idle Go heap pages that otherwise linger until background scavenging. TinyLID is only loaded for auto mode with multiple installed models, and is explicitly unloaded before loading the selected language model.
- Assets are never committed or bundled. `tools/asr/adapter/tinyasr/catalog.go` pins HTTPS URLs, byte sizes and SHA-256 for the shared engine bundle (Wasm, TinyLID language ID model `tinylid.bin`, and shared Silero VAD) plus the zh/en model files. Only an explicit user click starts a download, per item: the content card downloads/deletes the engine (Wasm, TinylID, VAD) separately from each language model, and deleting one keeps the others. Installed tree is `<userData>/asr/wasm/<sha12>/{tinyasr.wasm,tinylid.bin,vad.onnx}` and `<userData>/asr/models/<lang>-<sha12>/model.tzf`, each with an `installed.json` marker; installs stage in the same parent and atomically rename. Gzipped downloads decompress with limits (model 160 MiB, LID/VAD 32 MiB). Only one manager operation runs at a time per asset: the engine and each model can download independently and concurrently, while a duplicate download or delete for the same asset returns busy. Downloads can be canceled individually.
- Language selection: `auto` only considers installed language models. With one installed model it loads and uses that model directly without TinyLID; with several it loads TinyLID, calls `tinylid_detect` with the union of installed models' `DetectCode` values on buffered audio (first attempted after 1 s and then each additional second while recording, or on release), unloads TinyLID, then loads the selected model and streams the buffered audio into the session. Fixed languages require that language's model and the engine. Runtime readiness only validates the shared engine bundle and a usable model (no Wasm/model in memory); load errors surface after the utterance on release.
- `tools/asr/runtime` connects the hook, WASAPI capture, engine and injector. The low-level keyboard hook ignores `LLKHF_INJECTED`, swallows only the matched main key (including auto-repeat and key-up), passes modifier keys through, and ignores chords when this process is foreground so the settings shortcut recorder works. Recording starts only when ready and idle, caps at 120 s, and stops on main-key up or release of a required modifier. `tools/asr/audio` uses WASAPI shared mode with `AUTOCONVERTPCM` to 16 kHz mono PCM16 on an MTA thread and yields `[]int16` chunks; do not add cgo or real-device tests. Injection uses `SendInput` Unicode events only after re-checking that the original foreground window is still active; no clipboard, no focus changes. Non-Windows builds compile with unsupported stubs.
- `tools/asr/views/overlay` shows a bottom-center floating card (nearest display to the cursor, 72 DIP above the work area, compact 340 DIP while busy and 600 DIP wide when showing recognized text) for the current utterance: loading/recording/transcribing/injecting progress, live streaming partial text while recording/transcribing, then final recognized text, no-speech, or error. It creates the native window lazily on first busy phase, reuses it across phases, cancels/restarts the close timer when a new utterance begins, and destroys it 1 second after completion (including no-speech and error). The window is transparent, frameless, always-on-top, panel/skip-taskbar, with `DisableFocus`, `IgnoreMouseEvents`, and `ShowInactive` so it never takes focus or blocks the target app (`DisableMove` must stay unset because MyGo treats it as rejecting programmatic `SetPosition` too); runtime sets `PhaseLoading` while model preparation runs and switches to `PhaseRecording` when ready. Overlay tests inject a fake platform/window/timer and never create real windows.
- GPL-3.0-or-later: loading a user-downloaded tinyasr Wasm still runs GPL code in-process. Adapter attribution metadata supplies the license name and source/model links shown in the content page; keep them visible and confirm distribution obligations before release. Tests must use fakes (no real keyboard, focus, microphone, network, Wasm assets or PowerShell TTS).

## LLM chat (llm)

Tool id `llm`, directory `tools/llm/`, database owner `llm` with tables `llm_providers`, `llm_prompts`, `llm_chats`, `llm_messages`; no q-toolbar data or config is imported. `llm` is a background-activated tool: `Activate` only registers the floating-window runtime, and the window is created lazily on first deep link or toolbar action, reused while hidden, and destroyed on stop/shutdown. `Open` migrates, creates the store and one controller shared by the main page and floating window; the AI client uses a cloned default transport so Go's environment proxy still works, and `Close` calls `CloseIdleConnections()`.

Settings are `{"pinChat":false,"sendMode":"enter"}` in `toolSettings["llm"]`; `pinChat` makes the floating window always-on-top by default, and `sendMode` is `enter` (default, Shift+Enter breaks the line) or `alt+enter`. Both have controls in the tool settings page. There is no proxy setting or proxy UI. The composer's provider/model dropdown lists `provider/model` pairs from all providers and updates the chat's `provider_id` and optional `model` override together; the chat model takes precedence over the prompt model override and provider default. Opened chats scroll to the latest message; streaming follows the bottom smoothly until the user scrolls up, which pauses following and shows a floating scroll-to-bottom button; sending a message resumes following. Assistant reasoning renders as plain text in a height-limited scrollable Disclosure card that auto-expands while reasoning streams and auto-collapses when content starts or the stream ends, unless the user toggles it manually for that message; toggling pauses bottom following so expanding it does not jump the chat.

Prompt `agent` is a stable unique case-insensitive slug `[a-z0-9][a-z0-9-]{0,63}`. `Definition.ToolbarActions` contributes one action per prompt as `tool/llm/agent-<agent>` with the prompt name and localized description; `Run` builds `mytools://tool/llm?agent=<agent>&text=<selection>` through `link.AgentURL` and calls `Host.OpenLink`, so actions never load the tool or open the main page. Actions disappear when the prompt is deleted or the tool is disabled.

Deep link `mytools://tool/llm?agent=<agent>&text=<text>` opens the floating window directly with the selected text; missing, invalid, or unknown agents never create a chat and instead open the prompts page with a visible notice. Closing the floating window stops its stream and deletes an empty chat unless that chat is currently displayed by the main page. Main page and floating window share one controller, active session, and composer; navigation uses revisioned intents. Copy uses the shell `system/copy` action catalog, and messages render with MyGo `ui/markdown.View`/`Stream` with links routed to `Host.OpenExternal`. Tests use fake streamers, `httptest`, and fake window platforms; no test opens a real window or calls a real provider.

## Launch at login

The system settings page has a "开机启动" switch above the update frequency card. It reads and writes the OS launch-at-login state through `mygo.App.OpenAtLogin`/`SetOpenAtLogin`, wired in `main.go` into `Shell.SetOpenAtLogin`; OS state is the source of truth and is not stored in `settings.json`. Failed changes roll the switch back and show a localized error.

## Auto updates

`mygo.json` configures `updates` with the shared Ed25519 public key (`mygo keygen` output in `$APPDATA/mygo/update-keys/mygo-update.pub`, same key as q-toolbar) and GitHub repo `0x-jerry/my-tools`. `main.go` registers `mygo.Use(updater.Plugin)`: background check after ~10s then daily, update window + install/relaunch. Development builds have updates disabled. Release uploads need CI secret `MYGO_UPDATER_PRIVATE_KEY` matching that public key. `mygo build -upload` signs manifests and uploads to the draft release for `mygo.json`'s version (tag must match `v<version>`); `.github/workflows/release.yml` runs on `v*` tags. `CHANGELOG.md` is optional; without a matching version section the update window shows no release notes.

## Deep links

Deep links use `mytools://tool/<tool-id>?<query>`; `mytools://tool/vocab?action=add&word=xxxx` opens the vocab page with a new unsaved draft for the decoded word. The shell validates the common prefix, routes by exact tool ID through `Registry.DispatchLink`, and passes parsed query values to the tool's `Definition.DeepLink`; each tool owns its query schema and handling. Startup queues the latest raw URL until the shell is ready. Windows console-subsystem dev/debug runs detach their console when started with a `mytools:` argument, so protocol launches do not leave a terminal; release builds are GUI binaries. The vocab deep-link handler calls `Host.OpenTool`, which foregrounds the window, reuses the dirty-confirm flow, and queues one latest action per tool while a confirm dialog or its follow-up confirm is open. The app requests the single-instance lock so a second launch forwards its URLs to the first instance; `mygo.json` declares the scheme and startup also calls `RegisterURLScheme` for portable/dev builds. Deep links never save entries.

## Native messaging

The Chromium native messaging host name is `app.mytools.desktop`. `internal/nativemsg` reads 4-byte little-endian framed JSON envelopes `{"tool":"<id>","data":{...}}`, replying `{"ok":true}` or an error object. It only validates the envelope; each tool owns its payload validation and deep-link construction through `Definition.NativeLink`, dispatched by `Registry.NativeLink`. The vocab payload is `{"action":"add","word":"xxxx"}`. The app enters host mode before logging, locking or opening the database when Chromium supplies its `chrome-extension://` origin argument (Windows) or with `--native-messaging`. Host mode never touches the UI directly: it starts its own executable with the equivalent deep link and hidden window, so a running instance receives it through the normal single-instance and dirty-confirm flow. On Windows, `installer/windows.nsh` (wired through `windows.installerInclude`) writes the manifest with the extension ID under `%LOCALAPPDATA%\My Tools\native-messaging` and registers Chrome, Edge and Chromium `NativeMessagingHosts` keys; the uninstaller removes both. Updates replace app files without running installer hooks.

## Adding a tool

1. Add non-UI logic under `tools/<id>/`: model, store, controller (`Dirty() bool`, observers), and a `tool.SettingsModel` if the tool has settings.
2. Define `tool.Definition` with unique ID matching `[a-z0-9][a-z0-9-]*`, localized `Name func() string`, `Summary func() string`, `Tags func() []string`, `Settings`, and lazy `Open` that calls `env.DB(env.Ctx)` and `database.Migrate`.
3. Add migrations under `internal/database/migrations/`.
4. Add the tool's message catalogs under `tools/<id>/locales/{zh-Hans,en}.json`, add `tools/<id>/mygo.json` with `{"i18n":{"dir":"locales","source":"zh-Hans"}}`, add a `//go:generate go tool mygo generate .` directive, and run `go tool mygo generate ./tools/<id>`. Do not add tool keys to the root `locales/`.
5. Add views under `tools/<id>/views/` using only `internal/components`; implement `ContentView(ctrl, host)` and `SettingView(ctrl)`, plus optional `TrayView(host)` and `DeepLink` (see `tools/vocab/vocab.go` for the pattern) without touching `internal/controller/shell`.
6. Add the tool definition (with views attached) to `tools/all.go`; the shell picks up `Icon`, `ContentView`, `SettingView`, `TrayView`, `DeepLink`, and `Settings` automatically.
7. Extend `tool.Env` and `main.go` only if the tool needs a new shared dependency.
8. Add controller tests with in-memory SQLite in `tools/<id>/` and page tests with `ui.NewTester` in `tools/<id>/views/`.

## Testing and code style

- Tests must never hit real dictionary sites or open real audio output. Use `httptest` + fixtures for HTTP adapters and fake players/audio for playback. Never call PowerShell TTS in tests.
- Keep tests deterministic: disable transitions with `s.router.Transition = ui.PageNone`, drive async UI with `waitUI`/`tt.Frame()`.
- Vocab content tests live in `tools/vocab/views/content/` with a direct-view harness, settings tests in `tools/vocab/views/setting/`, and quick-add tray tests in `tools/vocab/views/tray/`; shell tests use fake Definitions only; vocab-specific integration tests live outside `internal/controller/shell`. Regenerate locale accessors after changing any `locales/*.json`; tool packages must not import the root `my-tools/locales`.
- App views: communicate in Chinese; no `python`.
- Comments are rare and explain only non-obvious "why"; no TODO/FIXME/changelog comments.
- Keep every file <= 400 lines; split by domain before crossing the limit. Avoid speculative abstractions and `utils`/`helpers`/`manager`/`common` modules.
- Do not touch generated/registry config files unnecessarily.
- `.agents/*-plan.md`, `/build/`, `/.tmp/` are gitignored.

## Input visualizer (input-visualizer)

- Tool id `input-visualizer`, no database or migrations; settings in `toolSettings["input-visualizer"]` as `{"enabled":false,"showKeyboard":true,"showMouse":true,"position":"bottom"}` (position one of `top`, `top-right`, `right`, `bottom-right`, `bottom`, `bottom-left`, `left`, `top-left`; legacy `keyboardAnchor` maps to `top`/`bottom`; invalid values normalize to `bottom`). Default off; the enable switch, display type checkboxes (keyboard/mouse), overlay position, preview and bottom privacy card all live on the content page and save immediately.
- `controller` owns settings and in-memory status (`Off`/`NoContent`/`Running`/`Failed`/`Unsupported`, error text, retry token) with separate settings/status subscriptions. `Open` only creates the shared controller; `Activate` creates the runtime and returns its idempotent stop. Hook install failure is reported as `Failed` status and retried via `Retry`/settings change, never returned from `Activate` (the shell does not retry failed activation).
- `input` owns platform-neutral event types and pure translation/filter helpers plus the Windows capture (`WH_KEYBOARD_LL`/`WH_MOUSE_LL` on one dedicated message-loop thread). Hook callbacks only copy fields and append to a session queue, ignoring injected events; draining, layout label lookup (`MapVirtualKeyExW(MAPVK_VK_TO_CHAR)`, never `ToUnicodeEx`) and foreground/monitor queries happen on the UI thread. Stop clears the active session before joining the thread so stale queued events are dropped. No key contents are logged or persisted. Non-Windows `Start` returns `ErrUnsupported`.
- `presentation` is a pure reducer with injected times: current held group, completed groups (2s, max 3), click effects (4 max, 500ms after release), latest wheel direction (500ms idle, reversal follows the newest tick immediately), and per-press key instance IDs and scroll IDs for overlay animations; `NextDeadline` returns no deadline when idle. Runtime schedules one cancellable timer from `NextDeadline`; animations are time-based, not frame-count based.
- `views/overlay` owns one click-through window for both keyboard and mouse visuals (prewarmed on enable, kept visible with an idle mouse while mouse display is enabled or otherwise empty, destroyed on stop), anchored in the latest event display's work area at the selected position: top/right/bottom/left centered or one of the four corners, with 24 DIP margin and clamping to the work area. The window has no background or panel: only two rows are drawn inside a fixed 600x130 transparent region aligned toward the anchored edge, so content changes never resize or move the window; the window is only repositioned when the display changes. The first row (84 DIP tall) holds one SVG mouse icon (56 DIP wide) that stays visible while mouse display is enabled; left/right/middle button regions highlight only while that button is held down, and the wheel carries four horizontal ribs that loop up/down (reversing live with scroll direction) in a highlight color while scrolling, then return to normal color at their last offset when scrolling stops. The second row (40 DIP tall) shows the latest keys in chronological order as SVG keycaps (pressed keycap shifted down over its base), capped at 10 units where a normal key counts 1 and a wide/special key such as Space counts 2; both rows stay reserved when empty. The window uses `IgnoreMouseEvents`, `DisableFocus`, `Transparent`, `Panel`, `AlwaysOnTop`, `SkipTaskbar`, `ShowInactive`, and leaves `DisableMove` unset so `SetPosition` works. Keycap and mouse visuals animate appearance, key press/release (the keycap base stays fixed while its cap and border sink/rise with the press spring and crossfade color), keycap exit in place (fade, shrink and lift), mouse press/release updates immediately while scroll ribs run on a frame loop only while scrolling (no whole-icon pulse or per-event token). Rows are keyed by press instance; overlay state keeps removed keycaps with a leaving flag and purges them after the exit duration, and transitions exclude Position so one keycap exiting or a mouse change never moves or restarts another visual. The content wrapper installs the theme once; unknown displays fall back to the first display.
- `views/runtime` reconciles settings into capture mask + surface: disabled → stop; unsupported → `Unsupported`; both show flags off → no hooks/windows and `NoContent`; config/retry changes restart (stop capture first, clear state, close surface). A new session renders an initial frame immediately so the idle mouse appears without waiting for input. Display changes clear mouse effects and keep keyboard. All state updates and window operations run on the UI thread; events carry a session generation.
- UI: `views/content` has the enable switch, display type checkboxes, position select, status/error/retry, preview and bottom privacy card; there is no settings view. Shared visuals live in `internal/components/inputvisual`; tool strings in `tools/input-visualizer/locales`; icon `keyboard` is registered in `internal/components/icons`. Tests use fake hooks/windows/clock; never install real hooks, create real windows, or touch real input.
