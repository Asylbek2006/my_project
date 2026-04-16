# ASCII Art web Stylize

ASCII Art web Stylize is a Go web application that turns user input into ASCII banner art with a polished, responsive interface.

## Highlights

- Clean server-side architecture using only Go standard packages
- Responsive UI with strong text contrast and consistent visual design
- Inline feedback for validation, successful generation, copy actions, and empty states
- Three supported banners: `standard`, `shadow`, and `thinkertoy`
- Cached templates and banner files for faster repeated requests
- Small automated test coverage for the core ASCII generator

## Project Structure

```text
ascii-art-web/
├── banners/
├── internal/
│   ├── ascii/
│   └── server/
├── static/
├── templates/
├── go.mod
├── main.go
└── README.md
```

## Run

```bash
go run .
```

The server starts on `http://localhost:9090`.

## Test

```bash
go test ./...
```

## Notes for Audit

- The site is fully self-contained and does not depend on external CSS or font providers.
- The layout remains usable on desktop and mobile widths.
- Error handling is explicit for bad routes, bad methods, invalid banner selection, malformed form data, and unsupported characters.
- Output is rendered inside a preserved `pre` block so alignment is maintained.

## Authors: 

Ibrakhim Nygyman
Asylbek Abdibay
