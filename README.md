# URL Shortener

The service is implemented in Go and currently exposes the same endpoint as the original Python prototype.

## Run locally

```sh
go run ./cmd/server
```

The server listens on port `8000` by default. Set `PORT` to override it.

```sh
curl http://localhost:8000/
# {"message":"Hello World"}
```

## Test

```sh
go test ./...
```

## Docker

```sh
docker compose up --build
```
