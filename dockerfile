FROM --platform=$BUILDPLATFORM oven/bun:1 AS ui

WORKDIR /tmp

COPY web/package.json .
COPY web/bun.lock .
RUN bun install --dev


COPY web/build.mjs .
COPY web/tsconfig.json .
COPY web/src ./src
COPY web/styles ./styles
RUN bun run build

FROM golang:1.27-bookworm AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ .
COPY internal/ ./internal/
COPY web/*.go web/
COPY --from=ui /tmp/dist web/dist

RUN CGO_ENABLED=0 go build -ldflags "-s -w" -o /server .

FROM backplane/upx:latest AS packer

COPY --from=builder /server /tmp/server
RUN upx --best --lzma -o /server /tmp/server

FROM debian:bookworm-slim

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
        ca-certificates \
        libgcc-s1 \
        passwd \
 && rm -rf /var/lib/apt/lists/* \
 && groupadd nonroot \
 && useradd \
      --gid nonroot \
      --no-create-home \
      --home-dir /nonexistent \
      --shell /usr/sbin/nologin \
      nonroot

WORKDIR /app
COPY --from=packer /server /app/server

USER nonroot
EXPOSE 8080
CMD ["/app/server"]
