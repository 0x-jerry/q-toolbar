# AGENTS.md

## Testing

The user runs the app and checks the UI. Do not start it or drive it yourself.

Allowed:

- `go test ./...`, or a single package, unit tests only
- `go build ./...`, `go vet ./...`, `gofmt -l`

Not allowed:

- Starting the app, `go tool mygo dev`, or any built binary
- PowerShell, screenshot, window-measurement, or UI-automation scripts
- Temporary test programs, seed scripts, or fixtures left in the repository.
  If you need one, delete it before you finish.

When a change can only be confirmed by looking at a window, make the change,
say what the user should check, and stop.

## Data

`dbPath` in `internal/app/app.go` points at `data.db` inside the app's user data
directory. Which directory that is depends on how the app runs:

| How it runs | User data directory |
| --- | --- |
| `go tool mygo dev` | `%APPDATA%\Quick Toolbar Dev` |
| Packaged build (`build/windows-amd64/Quick Toolbar.exe`) | `%APPDATA%\Quick Toolbar` |

The packaged app also keeps `config.json` there.

## Updates

Auto-updates go through MyGo's updater. To turn them on:

1. `go tool mygo keygen` generates a key pair. Keep the secret key out of the repository.
2. Add to `mygo.json`:

   ```json
   "updates": {
     "publicKey": "<contents of mygo-update.pub>",
     "github": "0x-jerry/q-toolbar"
   }
   ```

3. Build with `MYGO_UPDATER_PRIVATE_KEY=<contents of mygo-update.key>` and upload the release with `go tool mygo build -upload`.

Without that setup the tray's "Check for updates…" item reports that updates are not enabled.

## Project layout

```
main.go              wiring
internal/app         composition root: lifecycle, windows, config, triggers
internal/components  app widgets, each a struct with Render(c)
internal/placement   floating-window placement beside the cursor
internal/library     prompt and provider cache with CRUD
internal/toolbar     the prompt bar beside the cursor
internal/chat        conversation session and chat views
internal/hub         main window: chats, prompts, settings
internal/tray        tray icon and menu
internal/ai          OpenAI-compatible streaming client
internal/store       SQLite schema and repositories
internal/selection   global mouse hook and UI Automation text reading
internal/icons       embedded Carbon icon subset
internal/config      settings
internal/i18n        English and Chinese messages
internal/model       providers, prompts, chats, messages
design/              logo sources and rendered previews
tools/               icon generators
```

Every widget in `internal/components` is a struct of properties with a
`Render(c *ui.Context) ui.Element` method. Widgets hold no app state; the
feature controller owns it. See `internal/components/doc.go`.

## Assets

- `node tools/render-icons.cjs` re-renders `resources/icon.png` and `resources/tray.png` from `design/logo.svg` and `design/tray.svg`. It needs Microsoft Edge or Chrome for headless rendering.
- `node tools/genicons.cjs` regenerates the embedded Carbon icon subset from the vendored `design/carbon-icons.json`.
