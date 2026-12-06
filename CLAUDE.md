# Ferry

A small Go app that shares a folder or a local website from one computer to any other device's browser (same Wi-Fi, or anywhere via a Cloudflare tunnel), keeps a folder in sync from another Ferry computer, and transfers files with FTP/FTPS/SFTP servers. One binary, no account, Windows and Mac first (Linux builds too). Owner: S1xinch.

## Commands

```
go run .                 # open the app window (no args = app mode)
go run . files ~/Pics    # terminal version, see `go run . -h`
go vet ./... && go test -race ./...
GOOS=windows go vet ./... && GOOS=darwin go vet ./...   # always check both, there is per-OS code
scripts/build.sh [windows] [mac] [linux]                # release files into dist/
```

CI (`.github/workflows/ci.yml`) runs the tests on Ubuntu, Windows and macOS on every push to main.

## How it fits together

- `main.go`: no args (or macOS `-psn_`) runs the app; otherwise the terminal version (`parseArgs`, `runCLI`).
- `app.go`: the app. A local HTTP server on 127.0.0.1:47615 (or a random port) serves the window, guarded by a token cookie plus an `X-Ferry: 1` header (`guard`, `api`). `routes()` lists every endpoint. `state()` is polled by the window every 1.5s. Settings live in `settings.json` under `configDir()`.
- `panel.go`: the whole app window as one Go template (HTML, CSS, JS inline, no build step). Full-height layout: header with the pages, a list on the left and a 380px detail `aside` on the right, status `footer`. `body[data-page]` (`share`, `receive`, `transfer`) picks the page via `go()`. Settings, Connect, the trust prompt and `ask()` (in-window confirm/prompt) are `<dialog>`s; `ask()` settles on its buttons and the `cancel` event, not `close`, which Chrome does not always fire on reuse. `toast()` for short messages, `offline()` for the "Ferry is not running" overlay. `ui.go` has the shared `head` template with the Calm Blue colour tokens (copied from the Inventory app: blue accent, red/amber only for problems, always with a word and a shape), dark mode, and the visitor pages.
- `window_*.go`: the app window is native so the taskbar and Dock show Ferry. Windows: WebView2 via `jchv/go-webview2` (pure Go, no cgo), data in `configDir()/webview`, icon set from the exe's "APP" resource. Mac: WKWebView in Objective-C through cgo (`window_darwin.go`, export in `window_darwin_export.go`), so the Mac build in `scripts/build.sh` uses `CGO_ENABLED=1` with `clang -arch`; closing the window keeps Ferry running, the Dock icon reopens it, Cmd+Q goes through `stopApp`. Linux and non-cgo Mac builds use `window_other.go` and fall back. A second launch calls `GET /api/show?k=<token>` on the running copy. Links with `target=_blank` go to `POST /api/open` so they open in the real browser.
- `platform.go`: the fallback, a Chrome/Edge `--app` window or the browser. Do NOT call `hideWindow` on the browser launch (that caused the blank white window on Windows).
- `share.go` / `files.go` / `site.go` / `auth.go` / `network.go`: what visitors see. PIN login with lockouts, folder listing, uploads (never overwrite), zip download, reverse proxy for a website, LAN addresses, Cloudflare tunnel. A share can stop by itself (`config.stopAfter`, `share.expired`; the app's `stopWhenDue` clears `a.cur` and sets `a.stopped`). `fileShare.dropOnly` is the drop box: `serveDrop` only shows an upload page at `/` and 404s everything else, including `?zip` and `?manifest`, and the share is not announced to Receive.
- `activity.go`: names visitors from their User-Agent (`deviceName`, `who`), the per-share `visitors` list, and `openLog`, which notes opens and downloads once per visitor and file every 2 minutes. Range requests past byte 0, `?thumb` (list thumbnails) and Ferry's own mirror (`User-Agent: Ferry/<version>`) are left out.
- `logfile.go`: the problem log. `logf` also writes to `ferry.log` in `configDir()` (1 MB, one `.1` kept), with `scrub` hiding link tokens and the home folder. `/api/details` backs Settings > Copy details.
- `limit.go`: the share speed limit, one token bucket per share wrapping the handler (`--limit`, `settings.Limit` in MB/s).
- `removed.go`: the Replaced and removed list for receive mode (`.ferry-removed/<time>/`), Restore (as `name (restored).ext` when the path is taken or the other computer has it), and clearing folders older than 30 days unless `prefs.KeepRemoved`.
- `localfiles.go` + `trash_*.go`: new folder, rename and delete in the Transfer page's local pane. Delete goes to the Recycle Bin (`SHFileOperationW`), the Mac Trash (`NSFileManager`, cgo) or the freedesktop trash; `noTrash` in the reply makes the window ask before deleting for good.
- `login_*.go`: "Open Ferry when I sign in" (Run key on Windows, LaunchAgent on Mac, autostart entry on Linux), refreshed on each launch.
- `i18n.go` + `lang/*.json`: translations. English text is the key: `{{t "..." "name" v}}` in templates, `T("...", {name: v})` / `Tn(n, one, many)` in JS, `tr(lang, ...)` / `trn` / `phrase(s)` in Go. `pagesFor(lang)` clones the templates per language; the window follows `prefs.Language` or the computer (Accept-Language), visitors their browser. `i18n_test.go` extracts every key (also `errors.New` in the listed files) and fails on missing, stale or placeholder-mismatched translations; `FERRY_WORDS=1 go test -run TranslationsComplete` prints what is missing. New UI text must go through these, or the test fails. Only English ships for now (Mitch, 2026-12-03); the Settings > Language picker stays hidden until a second `lang/*.json` exists.
- `tray.go` + `tray_*.go`: the tray icon on Windows (Shell_NotifyIconW on the shell window that also does notifications, `tray_windows.go`) and the menu bar icon on Mac (NSStatusItem, `tray_darwin.go`). `trayMenu()` builds the menu every 2s; with a tray, closing the window keeps Ferry running (one-time `prefs.TrayHint` notification) and `--background` (used by open-at-sign-in) starts without the window.
- Right-click "Share with Ferry": `sharemenu_windows.go` (HKCU `Software\Classes\Directory\shell\Ferry`, runs `--share "<folder>"`, off with `prefs.HideShareMenu`), the Mac Finder service in `packaging/Info.plist` + `FerryServices` in `tray_darwin.go`. A running copy gets it via `/api/show?share=`; `offerShare` puts it in `state.Offer` and the window asks before sharing.
- `notify.go` + `notify_*.go` (Windows part in `tray_windows.go`): desktop notifications (visitor uploads and texts, long transfer batches, update ready), grouped per kind and sender for 4s, skipped while the window polls `/api/state?focus=1`, per-kind off switches in `prefs.Quiet`. Windows uses balloons on the tray icon (no cgo, click opens the window); Mac uses UNUserNotificationCenter from Ferry.app (cgo, `ferryNoteClicked` export) and osascript outside a bundle; Linux uses notify-send.
- `phone.go`: the public `/__ferry/icon.png` (`packaging/icons/touch.png`, full-bleed 512px) and `/__ferry/manifest.json` for home screens. The visitor pages in `ui.go` have phone CSS (`phone-head`: 44px targets, 16px inputs, fixed Send files button) and a List/Grid switch; `listPage.Photos` starts mostly-photo folders as a grid. The list shows Modified and Added (`added_*.go`: Windows creation time, Mac birth time, Linux statx btime, column hidden when unknown) and sorts in the page by name, date or size (`ferry-sort` in localStorage, folders first).
- `text.go`: the texts visitors and the window send each other, in memory per share (last 20, 10,000 characters each). Visitors use `/__ferry/texts` (POST must be JSON, refused on download-only shares); the window uses `/api/text` and `/api/text/clear`. Files mode only.
- `discover.go` (+ `broadcast_*.go`): UDP "who is sharing?" on port 47616. Asks every address on each local network (capped to a /22) plus broadcast, twice. Mac needs `NSLocalNetworkUsageDescription` in `packaging/Info.plist`.
- `mirror.go`: receive mode, keeps a local folder the same as another Ferry's shared folder.
- `update.go`: checks GitHub releases on open and every 6 hours, downloads in the background, checks it against the release's `SHA256SUMS` (made in the Release workflow; releases without one are still accepted), swaps itself on "Restart to update". Mac: refuses up front when running from App Translocation or an unwritable folder; the old bundle is left as `Ferry.app.old` and cleaned next launch.
- Transfer files (FileZilla-style):
  - `remote.go`: `remoteFS` interface with `ftpFS` (jlaffaye/ftp: plain, explicit TLS, implicit TLS; capped at TLS 1.2 because TLS 1.3 session tickets broke uploads) and `sftpFS` (pkg/sftp + x/crypto/ssh, password, keyboard-interactive, agent, default keys). Trust-on-first-use for SSH host keys and TLS certificates (`trustStore`, `trusted-servers.json`), `~/.ssh/known_hosts` honoured, changed keys refused. `safeName` guards every name coming from a server.
  - `transfer.go`: the queue, 1 to 3 workers (`prefs.Transfers`, default 2) each on its own connection; a refused extra connection lowers `limit` instead of failing. Folders expand into children when their turn comes; downloads write `.<name>.ferry-part` then rename, and keep the part on failure/cancel so Resume (`resumeJob`, `/api/transfer/resume`) carries on (FTP REST via `RetrFrom`/`StorFrom`, SFTP seek; starts over when sizes or the local file's time changed). Unfinished transfers are saved in `transfers.json` and come back as failed after a restart. `onIdle` reports a finished batch for notifications.
  - `passwords.go`: "Remember the password" via zalando/go-keyring (Credential Manager, Keychain, Secret Service), keyed by the connection; `connections.json` only has `saved: true`. A saved password that fails is forgotten.
  - `remote_api.go`: the HTTP handlers, browsing session (reconnects once if dropped), recent connections (`connections.json`, last 10, never passwords), local file listing (`:drives` on Windows).

## Conventions

- Copy in the UI, errors and README is plain, friendly English for non-technical people. No em dashes. No emoji icons, no pill-shaped buttons, no gradients. No browser `confirm()`/`prompt()`: use `ask()`.
- Buttons are outlined by default; `primary` is the one filled main action, `danger` is red text, `small` for toolbars, `on` for the selected page or choice.
- Errors returned to the window are lowercase sentences; the JS capitalises the first letter.
- Keep `go.mod` on Go 1.24. Newer `golang.org/x/crypto` bumps the go directive, so pin with `GOTOOLCHAIN=local go get ...@version` (crypto is on v0.48.0).
- Tests that open files must close them before `t.TempDir` cleanup, or Windows CI fails. Skip tests that rely on Unix paths on Windows rather than weakening them.
- Commits: short imperative subject, a body explaining why in plain words.

## Releasing

Change `VERSION` (like `0.3.1`) and rewrite `RELEASE_NOTES.md` (the release text: what's new, then the download steps) in a PR. When it is merged into main, the Release workflow tags `v<VERSION>`, tests, builds Windows/Linux on Ubuntu and the universal signed Mac app on macOS, then publishes the release. If that tag already exists it does nothing. The version in the apps comes from the tag (`-X main.version`). Pushing a `v*` tag by hand also still works. Claude's cloud sessions cannot push tags, which is why the VERSION file exists.

## Current state (2026-12-03)

- v0.1.6 (Transfer files), v0.2.0 (Calm Blue redesign), v0.2.1 (native window), v0.3.0 and v0.3.1 are published.
- The app icons in `packaging/icons` were recoloured from the green originals by script; there is no source artwork file.
- FTP, FTP over TLS and implicit FTPS are tested against a real server in `ftp_test.go` (fclairamb/ftpserverlib v0.30.0, the last one on Go 1.24). The Windows drives list has a Windows-only test.
- In v0.3: Visitors list and fuller activity, stop sharing by itself, sending text both ways, drop box mode (`--drop`, `--stop-after` in the terminal version), receive mode no longer overwriting your own files, and a "Tell me on GitHub" link in Settings > About that opens the issue templates in `.github/ISSUE_TEMPLATE`.
- The v0.3 and v0.4 features have only been checked in headless Chromium, not in the real WebView2 and WKWebView windows. The Recycle Bin and Mac Trash code runs in CI tests; the Run key and LaunchAgent have not been tried on a real machine.
- v0.4.0 "Safe and steady" is published: update checksums, problem log, restore replaced files, local rename/delete, speed limit, open at sign-in, keyboard pass.
- v0.5.0 is published: keychain passwords, resume and 2-3 parallel transfers, desktop notifications, phone-friendly visitor page, and the Mac fix for relaunching after an update before the old copy exits (from PR #8). Notifications and the keychain have only run in CI and headless Chromium, not on a real Windows or Mac desktop.
- v0.6 is on `claude/project-thread-9nr9x9` (VERSION not bumped yet): translation system (English only), tray / menu bar icon, close-to-tray, right-click Share with Ferry. The Mac tray and Finder service compile only in macOS CI; none of it has been tried on a real desktop.
- The roadmap for v0.6 to v0.7 is in the design doc linked from the project (keychain passwords, resume and parallel transfers, notifications, phone page, tray icon, right-click share, languages, two-way sync).

## Testing the window by hand

`go run .` opens it. For a headless check, serve `a.routes()` from a throwaway test on a spare port (the `app.port` must match, the guard checks the Host header) with `token: "secret"`, open `http://127.0.0.1:<port>/?k=secret` in headless Chrome, and drive it with the DevTools protocol. To see states that need a real share, server or second computer, replace `window.fetch` in the page to return a made-up `/api/state` (and `/api/remote/list`, `/api/discover`); starting a real share from a test binary triggers a Windows Firewall prompt. `pyftpdlib` gives quick FTP and FTP-over-TLS servers for manual checks.
