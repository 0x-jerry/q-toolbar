# AGENTS.md

## Data

`dbPath` in `internal/app/app.go` is `data.db` inside the app's user data
directory, which depends on how the app runs:

| How it runs | User data directory |
| --- | --- |
| `go tool mygo dev` | `%APPDATA%\Quick Toolbar Dev` |
| Packaged build (`build/windows-amd64/Quick Toolbar.exe`) | `%APPDATA%\Quick Toolbar` |

## Testing

The user runs the app and checks the UI themselves. Do not verify changes by
driving the application.

Allowed:

- `go test ./...` or a single package, unit tests only.
- `go build ./...`, `go vet ./...`, `gofmt -l`.

Not allowed:

- Starting the app, `go tool mygo dev`, or any built binary.
- PowerShell, screenshot, window-measurement or UI-automation scripts.
- Temporary test programs, seed scripts or fixtures left in the repository.
  If one is ever needed, delete it before finishing.

When a change can only be confirmed by looking at a window, make the change,
say what the user should check, and stop.
