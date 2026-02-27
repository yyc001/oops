# Contributing

Thanks for contributing to Oops CLI.

## Development

- Go version: 1.26+
- Build: `go build ./...`
- Run: `go run . "your prompt"`

## Code Style

- Keep changes focused and minimal.
- Follow existing project structure and naming.
- Run `gofmt` on changed Go files.

## Git

- Use clear commit messages, for example:
  - `feat: add normal chat flow`
  - `fix: handle empty ai response`
  - `chore: update docs`

## Line Endings

This repository uses `.gitattributes` for line-ending normalization:

- Source/docs (`.go`, `.mod`, `.sum`, `.md`, `.toml`) use LF.
- Windows scripts (`.bat`, `.cmd`, `.ps1`) use CRLF.

Please avoid overriding these rules in local tools.
