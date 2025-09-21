# FalconFly 3dfx Site Wrapper

A Go-based web server that wraps legacy HTML pages of FalconFly website with modern styling, popups, and JS enhancements, while preserving original content and metadata.

## Why???
It was one of the earliest Go experiences I ever had, I wanted to put my energy into something.

---

## Features

- Serves original static files from `/falconfly`.
- Dynamically wraps legacy `.htm` and `.html` files with a common layout.
- Injects popups for images, text files, and iframes.
- Converts legacy `<font>` tags and images to modern HTML + SVG icons.
- Preserves original `<title>` and `<meta>` tags for SEO.

---

## Requirements

- Go 1.21+
- Fiber v2
- Fiber Django template engine

---

## Setup

1. Clone the repository:
```bash
git clone https://github.com/keshon/falconfly-wrapper.git
cd falconfly-wrapper
````

2. Install dependencies:

```bash
go mod tidy
```

3. Run the server:

```bash
go run cmd/falconfly/main.go
```

4. Open your browser:

```
http://localhost:3000
```

---

## License

MIT License
