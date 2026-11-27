# ASCII Art Stylize

A web-based ASCII art generator written in Go. Enter text in the browser,
choose a banner style, and generate a stylized ASCII art result.

## Features

- Standard, Shadow, and Thinkertoy banner styles
- Multi-line text input
- Clear/reset control
- Retro terminal-inspired output
- Error pages for invalid routes, methods, and banner selections

## Requirements

- Go 1.25 or newer

## Run the application

From the project directory, start the server:

```bash
go run .
```

Open <http://localhost:8080> in your browser.

## Usage

1. Enter text in the input field.
2. Select one of the available banner styles.
3. Click **Generate Art**.
4. The generated output appears in the terminal panel below the form.

Use the **Clear** button to reset the form.

## Routes

| Method | Route | Description |
| --- | --- | --- |
| `GET` | `/` | Displays the ASCII art generator |
| `POST` | `/ascii-art` | Generates ASCII art from the submitted text and banner |
| `GET` | `/static/*` | Serves CSS and other static files |

## Project structure

```text
.
├── main.go
├── go.mod
├── banners/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
├── static/
│   └── style.css
└── templates/
    ├── index.html
    └── error.html
```
