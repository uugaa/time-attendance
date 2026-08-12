# Build context: ./backend
FROM golang:1.25-alpine AS build

WORKDIR /src
RUN apk add --no-cache git ca-certificates tzdata

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api .

FROM alpine:3.20

RUN apk add --no-cache ca-certificates tzdata && \
    adduser -D -u 10001 app
ENV TZ=UTC

WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /src/pkg/config/config.yml /app/pkg/config/config.yml

RUN mkdir -p /app/log /app/keys && chown -R app:app /app
USER app

EXPOSE 8080
ENTRYPOINT ["/app/api"]
