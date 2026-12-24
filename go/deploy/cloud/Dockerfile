FROM golang:1.26.12-alpine@sha256:4d2cf55d41880773be5cf6ad35fbdd53d3555d44e476a7892594482eac973bbe AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/monitor ./cmd/trpc-monitor
FROM alpine:3.22@sha256:49340b346798875b5592e5d420241f2f9cfba5f47e62ebb1446a1b34734e898f
RUN apk add --no-cache ca-certificates tzdata wget && adduser -D -u 10001 monitor && mkdir -p /app/var && chown monitor:monitor /app/var
COPY --from=build /out/monitor /app/monitor
USER 10001:10001
WORKDIR /app
HEALTHCHECK --interval=15s --timeout=3s --start-period=20s --retries=3 CMD wget -qO- http://127.0.0.1:19029/livez >/dev/null || exit 1
ENTRYPOINT ["/app/monitor", "--root", "/app", "run", "--managed", "cloud"]
