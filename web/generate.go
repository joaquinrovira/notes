package web

import _ "embed"

//go:generate bun run build
//go:generate go run ./cmd/pages -dir src/pages

//go:embed dist/ssr.js
var SSRBundle []byte

//go:embed dist/app.js
var AppBundle []byte

//go:embed dist/styles.css
var CSSBundle []byte
