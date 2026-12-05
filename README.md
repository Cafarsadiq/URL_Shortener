# URL Shortener

A lightweight, fast URL shortener web application built with Go standard library.

## Features
- Shorten long URLs with collision-safe random codes
- Thread-safe in-memory storage
- Input validation and protocol sanitization (`http`/`https`)
- Graceful shutdown and configurable timeouts
- Clean, responsive UI with one-click copy

## Tech Stack
- **Backend:** Go (`net/http`, `html/template`, `log/slog`)
- **Frontend:** HTML5, CSS3, Vanilla JS
- **Deployment:** Docker, Docker Compose

## Quick Start

### Run locally
1. Clone the repository:
   ```bash
   git clone https://github.com/Cafarsadiq/URL_Shortener.git
   cd URL_Shortener

   ```
2. Start the server:
   ```bash
   go run .
   ```
3. Open `http://localhost:8080` in your browser.

### Run with Docker
```bash
docker compose up -d --build
```

## Configuration

| Variable | Default | Description |
| :--- | :--- | :--- |
| `PORT` | `8080` | Server listening port |
| `BASE_URL` | `http://localhost:8080` | Base URL used for generated short links |
