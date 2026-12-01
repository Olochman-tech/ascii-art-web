# ASCII Art Web

## Description

ASCII Art Web is a Go web application that converts user-entered text into ASCII art. It offers three built-in styles: `standard`, `shadow`, and `thinkertoy`. The renderer and character patterns are included; no external banner files or previous CLI project are required.

## Authors

Add your name and team members' names here.

## Usage

1. Install Go 1.22 or later.
2. Open a terminal in this project directory.
3. Run tests: `go test ./...`
4. Start the server: `go run .`
5. Open `http://localhost:8080` in your browser.
6. Enter text, select a banner style, and submit.

## Implementation details

The application uses Go's standard `net/http` package for routing and form processing, and `html/template` to render the page. The renderer uses built-in 5-by-7 glyphs to form seven-line ASCII art. Lowercase letters are converted to uppercase. It supports A-Z, 0-9, spaces, and common punctuation. Unsupported characters and invalid banner names return errors. Only the Go standard library is used.
