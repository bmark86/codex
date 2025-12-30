# Lotto 6aus49 Archiv Viewer

Full-stack example that fetches lotto archive data from lottozahlenonline.de, parses the HTML, and exposes a small API plus React UI.

## Backend

```bash
go run ./cmd/server
```

Configuration via environment variables:

- `BACKEND_PORT` (default `8080`)
- `FRONTEND_ORIGIN` (default `http://localhost:5173`)
- `USER_AGENT` (default `LottoViewer/1.0`)
- `CACHE_TTL` (default `6h`)
- `HTTP_TIMEOUT` (default `15s`)
- `RATE_LIMIT_WINDOW` (default `1s`)
- `LOTTO_SOURCE_URL` (defaults to lottozahlenonline.de archive)

Backend features:
- Rate limiting (max 1 request/second by default)
- Configurable User-Agent and timeouts
- Optional in-memory cache with TTL for the archive pages
- CORS enabled for the configured frontend origin
- Endpoints:
  - `GET /api/years`
  - `GET /api/draws?year=YYYY&top=10&force=true` (force bypasses cache)

## Frontend

```bash
cd web
npm install
npm run dev
```

Vite dev server proxies `/api` to `http://localhost:8080`.

## Notes
- Data is sourced from the third-party site `lottozahlenonline.de`; responses are parsed from HTML, not an official API.
- The backend enforces minimal rate limiting and caching to reduce load on the external source.
- Parser logic aims to be resilient to small HTML changes by focusing on table structure and text content instead of fragile CSS classes.
