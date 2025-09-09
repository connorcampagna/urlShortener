# URL Shortener (Go + Gin)

Simple in-memory URL shortener service.

## Endpoints

1. `POST /create`
   - Body: `{"url": "https://www.google.com"}`
   - Response: `{"short_url": "http://localhost:8080/u/ABC123"}`
2. `GET /u/:short_code`
   - Redirects (302) to the original URL if found.
   - 404 JSON if the code is unknown.

## Run

```bash
go run .
```

## Example

```bash
curl -X POST -H 'Content-Type: application/json' \
  -d '{"url":"https://www.google.com"}' \
  http://localhost:8080/create
```

Then open the returned `short_url` in your browser.

## Notes
- In-memory storage only; restarting the server clears data.
- Random 6-character alphanumeric codes.
- Add persistence (e.g., Redis / DB) or analytics as future enhancements.
