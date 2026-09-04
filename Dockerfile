FROM golang:1.24-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /url-shortener ./cmd/server

FROM alpine:3.21

RUN adduser -D -H -u 10001 appuser
COPY --from=build /url-shortener /usr/local/bin/url-shortener
USER appuser
EXPOSE 8000

ENTRYPOINT ["url-shortener"]
