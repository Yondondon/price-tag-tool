# Price Tag Converter

A simple price tag converter built to simplify and speed up working with price tags.

I originally developed this tool for personal use to solve a problem at work: the existing price tag generator lacked the templates I needed. This utility allows me to adapt price tags to specific formats and makes the workflow faster and easier.

It is also used by my colleagues.

## Tech Stack

- **Go** — application backend
- **React** — user interface
- **Wails 3** — desktop application framework

## How it works

The input is a PDF with one price tag per page. The result is an A4 PDF saved next to it as `<name>_converted.pdf`; existing files are never overwritten.

- **Auto grid** — set the tag size, and the app fits as many tags as possible on a sheet and draws cut lines.
- **Template** — a fixed 3 × 7 sheet with 63.5 × 38.1 mm labels, without cut lines.

## Project Structure

```
main.go               window and app startup
internal/service/     API called by the frontend, user-facing error messages
internal/converter/   sheet layouts and PDF composition
internal/storage/     reading the input and saving the result
frontend/             React UI
build/                macOS and Windows build configuration
```

## Development

Requires Go 1.27.5+, Node.js 22.12+, pnpm and the Wails CLI:

```bash
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0
```

| Command | What it does |
|---|---|
| `wails3 dev` | Run with hot reload |
| `go test ./internal/...` | Run tests |
| `wails3 package` | Build `bin/price-tag-tool.app` (on macOS) |
| `wails3 build GOOS=windows GOARCH=amd64` | Build `bin/price-tag-tool.exe` for regular Windows PCs |

After changing exported methods in `internal/service`, regenerate the bindings with `wails3 task common:generate:bindings`.

## Screenshots

![Main Window](./screenshots/main-window.png)
