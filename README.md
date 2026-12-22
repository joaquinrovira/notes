<div align="center">

# Notes

<img src=".img/hero.png" alt="Hero banner" width="800" />

</div>

Notes is a Go web application for publishing private, file-backed content and granting scoped access through expiring magic links. It can read content from a local directory or keep a working copy synchronized with a Git repository. The admin interface is built with React and Inertia; pages can be rendered on the server as well as in the browser.

## How it works

### Content storage

The server exposes two views of the configured content store:

- `static/` is served publicly under `/s/` (with `/~/` retained as a compatibility alias).
- `data/` is served under `/n/` and protected by token authorization.

Set `STORE=fs` to use a local directory, or `STORE=git` to clone a repository. The Git backend discovers the remote default branch when one is not specified, then checks for updates every 15 seconds and resets its working tree when the remote branch advances.

The file-serving handler supports directory `index.html` files and extensionless paths that resolve to `.html` files.

### Magic-link access

An administrator signs in at `/d/login` using `ADMIN_PASSWORD`. The admin interface provides a magic-link generator at `/d/links` and a content file browser at `/d/files`.

A generated link contains an encrypted token with a home path, allowed path prefixes, and optional time limits. Tokens are JSON payloads encrypted with AES-256-GCM and URL-safe Base64 encoded. The login endpoint, `/auth/login`, verifies the link and sets an HTTP-only authentication cookie. Requests under `/n/` must present a verified, unexpired token whose allowed prefixes match the requested path.

Token fields:

| Field | Purpose |
| --- | --- |
| `home` | Default content path after login. |
| `allows` | Comma-separated path prefixes granted to the token by the admin form; stored as a list in the token. |
| `naf` | Latest time at which the magic link can be used to log in. |
| `exp` | Token expiration time, also applied to the authentication cookie. |
| `nbf` | Not-before timestamp carried in the token for countdown-related UI. |

The Go login handler checks `naf`; protected requests check `exp` and the allowed path prefixes. `nbf` is included in the token payload, but is not independently enforced by the Go authorization middleware.

## React and Inertia rendering

The UI uses Inertia to connect Go page handlers to the React frontend. Go handlers select a page and provide serialized props; Inertia then either hydrates the browser app from the page payload or uses server-rendered HTML.

The server-side rendering path is implemented in `internal/ui/render/qngg`:

1. At startup, a renderer creates a QNGG JavaScript runtime, evaluates the bundled polyfills, and loads `web.SSRBundle`.
2. The bundle exposes `globalThis.__inertiaRender`, which accepts an Inertia page payload and returns rendered HTML.
3. Each render runs against a runtime restored from a startup snapshot, keeping requests isolated from previous renders.
4. A renderer pool (configured with a size of 10) allows multiple SSR requests to run concurrently, with each runtime serialized while it is in use.

`internal/ui/inertiautil` connects this renderer to `inertia-go` through an HTTP transport adapter. If server rendering fails, the adapter returns an error response so Inertia can fall back to its normal client-side rendering path. The HTML shell includes the SSR body and head when available; otherwise it emits the Inertia page payload in `#app` for the browser bundle.

The browser JavaScript and CSS bundles are served as `/bundle.js` and `/bundle.css`. They use ETags and long-lived immutable cache headers. The Inertia asset version is derived from both bundle hashes so a change to either asset invalidates the client version.

## Routes

| Route | Purpose | Access |
| --- | --- | --- |
| `/` | Landing page; a valid token may redirect to its configured home path. | Public |
| `/s/*` | Static assets from the store's `static/` directory. | Public |
| `/~/` | Compatibility alias for `/s/`. | Public |
| `/auth/login` | Exchanges a magic-link token for an authentication cookie. | Link token |
| `/n/*` | Serves protected content from the store's `data/` directory. | Valid content token |
| `/d/login` | Admin login. | Public login page |
| `/d/` | Admin dashboard. | Admin session |
| `/d/links` | Generate scoped magic links. | Admin session |
| `/d/files` | Browse the content file tree. | Admin session |
| `/p/*` | Preview available React pages. Enabled when `DEVELOPMENT` is set. | Development only |

`/favicon.ico` redirects to `/s/favicon.ico`.

## Configuration

Configuration is read from the process environment, with values from a local `.env` file as fallback. Process environment variables take precedence.

| Variable | Default | Description |
| --- | --- | --- |
| `ADMIN_PASSWORD` | Required | Password for the admin interface. |
| `ENCRYPTION_KEY` | Development fallback | Exactly 32 bytes; used for AES-256-GCM token encryption. Set this explicitly outside local development. |
| `STORE` | `git` | Content backend: `git` or `fs`. |
| `STORE_FS_PATH` | `.` | Root directory when `STORE=fs`. |
| `GIT_URL` | Required for `git` | Repository URL used by the Git backend. |
| `GIT_USER` | `git` | Git HTTP Basic Auth username. |
| `GIT_TOKEN` | Empty | Git HTTP Basic Auth password or personal access token. |
| `BASE_URL` | `https://127.0.0.1:<LISTEN_PORT>` | Base URL used by Inertia. |
| `LISTEN_PORT` | `8080` | HTTP port. |
| `LISTEN_ADDRESS` | `0.0.0.0` | Listen address, unless `SOCKET` is set. |
| `SOCKET` | Derived from address and port | Full listen socket, for example `0.0.0.0:8080`. |
| `ENV` | Unset | Set to `production` to enable production cookie settings. |
| `DEVELOPMENT` | Unset | Set to enable the React page preview route. |
| `LOG_LEVEL` | `debug` | Log level. |
| `LOG_FORMAT` | `text` | Log format: `text` or `json`. |

**Security note:** when `ENCRYPTION_KEY` is missing, the application logs a warning and uses a built-in development key. Configure a unique 32-byte key in every deployed environment.

## Run locally

Use the Go version declared in `go.mod` (1.27.5) and Bun for the frontend build. Build the frontend bundle first:

```sh
cd web
bun install --dev
bun run build
cd ..
```

Configure the server, for example with a local content directory:

```dotenv
ADMIN_PASSWORD=change-me
ENCRYPTION_KEY=0123456789abcdef0123456789abcdef
STORE=fs
STORE_FS_PATH=./content
BASE_URL=http://localhost:8080
LISTEN_PORT=8080
```

Then start the Go server:

```sh
go run ./cmd
```

For a Git-backed store, set `STORE=git` and provide `GIT_URL` (and credentials if the repository is private). The Dockerfile builds the frontend with Bun, compiles the Go server, and packages it into a non-root Alpine image listening on port `8080`.

## Project layout

- `cmd/` — application startup, middleware setup, and HTTP route registration.
- `internal/store/` — filesystem and Git-backed content stores and file serving.
- `internal/notes/` — magic-link authentication, admin login, link generation, and file browsing.
- `internal/ui/inertiautil/` — Inertia page rendering, asset serving, and the SSR bridge.
- `internal/ui/render/qngg/` — JavaScript runtime setup, pooled React SSR execution, and runtime snapshot restoration.
- `internal/ui/render/polyfills/` — browser API polyfills needed by the server-side JavaScript runtime.
- `web/` — React frontend and Bun build inputs (bundled assets are consumed by the Go `web` package).
