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

Auto-updates go through MyGo's updater, configured under `updates` in
`mygo.json`: the public key of `go tool mygo keygen` and the repository whose
releases serve the manifests.

`.github/workflows/release.yml` runs on a `v*` tag, or by hand. On a tag it
publishes the release first, with notes from the shared
`0x-jerry/workflows/.github/workflows/changelog.yml`, then builds and uploads
the files into it. A manual run has no tag, so it only builds `mygo.json`'s
version and `mygo build -upload` leaves a draft release to publish yourself.

`node tools/bump-version.cjs patch` bumps `mygo.json`, commits it as
`chore: release vX.Y.Z` and tags that commit; `minor`, `major` and an explicit
version work too, and `--push` pushes the branch and tag, which starts the
release. Without `--push` it prints the push. The version `mygo.json` already
has is only tagged, for the first release.

Both paths need the secret `MYGO_UPDATER_PRIVATE_KEY`, holding the contents of
`mygo-update.key`; without it `-upload` fails rather than shipping unsigned.
`mygo build` uploads to the release of `mygo.json`'s version whichever tag
started the run, so the workflow's first job fails when the tag and the
version disagree: tag `v2.1.0` must come with `"version": "2.1.0"`.

The update window shows the version's section of `CHANGELOG.md`, carried in
the manifest; the repository has none, so it shows no notes. A tag push's
release body comes from `changelogithub` instead, which only the release page
shows.

To build and upload by hand:

```sh
MYGO_UPDATER_PRIVATE_KEY=<contents of mygo-update.key> go tool mygo build -upload
```

Without the `updates` setup the tray's "Check for updates…" item reports that
updates are not enabled.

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
internal/platform    the OS seam for selection, and windows/ its Win32 hook, UI Automation and MSAA readers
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
