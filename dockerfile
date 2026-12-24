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

FROM golang:1.27-alpine AS builder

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

FROM gcr.io/distroless/static:nonroot

USER nonroot
WORKDIR /app
COPY --from=packer /server /app/server

EXPOSE 8080
CMD ["/app/server"]
