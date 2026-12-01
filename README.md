# ASCII Art Web

A browser-based ASCII art generator built with Go. Users can enter text, select an artistic banner style, and generate ASCII art directly from a web interface.

## Features

- Generate ASCII art from user-entered text.
- Three built-in banner styles:
  - Standard
  - Shadow
  - Thinkertoy
- Simple browser-based interface.
- Input validation and error handling.
- Built-in character patterns; no external banner files required.
- Automated tests for the rendering functionality.

## Technologies Used

- Go 1.22+
- HTML
- CSS
- Go `net/http`
- Go `html/template`
- Go testing package

## Getting Started

### Prerequisites

Install Go version 1.22 or later.

### Installation

Clone the repository:

```bash
git clone https://github.com/Olochman-tech/ascii-art-web.git
```

Navigate into the project directory:

```bash
cd ascii-art-web
```

### Run the Application

Start the web server:

```bash
go run .
```

Open your browser and visit:

```text
http://localhost:8080
```

Enter your text, select a banner style, and submit the form to generate ASCII art.

## Running Tests

Run the automated tests with:

```bash
go test ./...
```

## Implementation Details

The application uses Go's standard `net/http` package to handle HTTP requests and form submissions.

The `html/template` package is used to render the web interface.

The ASCII art renderer uses built-in 5-by-7 character glyphs to generate seven-line output. Lowercase letters are converted to uppercase.

Supported characters include letters A-Z, digits 0-9, spaces, and common punctuation.

Invalid banner names and unsupported characters are handled through error responses.

The application uses only the Go standard library and does not require external dependencies.

## Author

**Abu Oloche Samuel**

GitHub: https://github.com/Olochman-tech

## Project Purpose

This project demonstrates practical experience with Go web development, HTTP request handling, HTML templating, input validation, error handling, and automated testing.