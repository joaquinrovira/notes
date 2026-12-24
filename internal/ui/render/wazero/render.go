package render

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"errors"
	"fmt"
	"log/slog"
	"strconv"
	"sync"

	qjs "github.com/aperturerobotics/go-quickjs-wasi-reactor/wazero-quickjs"
	"github.com/joaquinrovira/notes/internal/ui/render/polyfills"
	"github.com/tetratelabs/wazero"
)

const resultPrefix = "\x1e__RENDER__:"

// errSessionPoisoned marks errors where the underlying Wasm/QuickJS instance
// may be closed, trapped, or left in an inconsistent state and must be rebuilt.
var errSessionPoisoned = errors.New("reactor session poisoned")

type renderEnvelope struct {
	OK    bool   `json:"ok"`
	HTML  string `json:"html,omitempty"`
	Error string `json:"error,omitempty"`
}

type Renderer struct {
	log     *slog.Logger
	mu      sync.Mutex
	cache   wazero.CompilationCache
	bundle  []byte
	session *reactorSession
}

type reactorSession struct {
	wasmRT wazero.Runtime
	js     *qjs.QuickJS
	stdout bytes.Buffer
	stderr bytes.Buffer
}

func New(log *slog.Logger, bundle []byte) (*Renderer, error) {
	if len(bundle) == 0 {
		return nil, fmt.Errorf("empty bundle")
	}

	r := &Renderer{
		log:    log,
		cache:  wazero.NewCompilationCache(),
		bundle: append([]byte(nil), bundle...),
	}

	session, err := r.newSession(context.Background())
	if err != nil {
		_ = r.cache.Close(context.Background())
		return nil, err
	}
	r.session = session

	return r, nil
}

func (r *Renderer) Close() error {
	r.mu.Lock()
	defer r.mu.Unlock()

	var err error
	if r.session != nil {
		err = r.session.close(context.Background())
		r.session = nil
	}
	if r.cache != nil {
		_ = r.cache.Close(context.Background())
		r.cache = nil
	}
	return err
}

func (r *Renderer) Render(ctx context.Context, v any) (string, error) {
	if data, ok := v.(map[string]any); ok {
		r.log.Debug("rendering", "Page", data["component"], "Url", data["url"])
	}

	payload, err := json.Marshal(v)
	if err != nil {
		return "", fmt.Errorf("marshal payload: %w", err)
	}

	r.mu.Lock()
	defer r.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return "", err
	}
	if r.session == nil {
		return "", fmt.Errorf("renderer runtime is closed")
	}

	html, err := r.session.render(ctx, string(payload))
	if err != nil {
		if errors.Is(err, errSessionPoisoned) || ctx.Err() != nil {
			if recErr := r.recreateLocked(context.Background()); recErr != nil {
				r.log.Warn("failed to recreate reactor session", "Error", recErr)
			}
		}
		if ctx.Err() != nil {
			return "", fmt.Errorf("eval __inertiaRender: %w", ctx.Err())
		}
		r.log.Warn("failed render", "Error", err)
		return "", fmt.Errorf("eval __inertiaRender: %w", err)
	}

	return html, nil
}

func (r *Renderer) newSession(ctx context.Context) (*reactorSession, error) {
	cfg := wazero.NewRuntimeConfig().
		WithCompilationCache(r.cache).
		WithCloseOnContextDone(true)

	wasmRT := wazero.NewRuntimeWithConfig(ctx, cfg)
	s := &reactorSession{wasmRT: wasmRT}

	modCfg := wazero.NewModuleConfig().
		WithStdout(&s.stdout).
		WithStderr(&s.stderr)

	js, err := qjs.NewQuickJS(ctx, wasmRT, modCfg)
	if err != nil {
		_ = wasmRT.Close(context.Background())
		return nil, fmt.Errorf("new quickjs: %w", err)
	}
	s.js = js

	if err := js.Init(ctx, []string{"qjs", "--std"}); err != nil {
		_ = s.close(context.Background())
		return nil, fmt.Errorf("init quickjs: %w", err)
	}

	if err := s.evalWithStack(ctx, polyfills.Polyfills, "polyfills.js"); err != nil {
		_ = s.close(context.Background())
		return nil, fmt.Errorf("polyfills: %w", err)
	}

	if err := s.evalWithStack(ctx, string(r.bundle), "ssr.js"); err != nil {
		_ = s.close(context.Background())
		return nil, fmt.Errorf("bundle: %w", err)
	}

	s.resetIO()
	return s, nil
}

func (r *Renderer) recreateLocked(ctx context.Context) error {
	if r.session != nil {
		_ = r.session.close(ctx)
		r.session = nil
	}
	session, err := r.newSession(ctx)
	if err != nil {
		return err
	}
	r.session = session
	return nil
}

func (s *reactorSession) render(ctx context.Context, payloadJSON string) (string, error) {
	s.resetIO()

	script := fmt.Sprintf(`
(function () {
  const emit = (obj) => {
    std.out.puts(%s + JSON.stringify(obj) + "\n");
    std.out.flush();
  };
  Promise.resolve()
    .then(() => globalThis.__inertiaRender(%s))
    .then(
      (html) => emit({ ok: true, html: String(html) }),
      (err) => emit({ ok: false, error: String(err && err.stack ? err.stack : err) })
    );
})();
`, strconv.Quote(resultPrefix), strconv.Quote(payloadJSON))

	if err := s.js.EvalWithFilename(ctx, script, "render.js", false); err != nil {
		return "", fmt.Errorf("%w: %w", errSessionPoisoned, s.withStderr(err))
	}
	if err := s.js.RunLoop(ctx); err != nil {
		return "", fmt.Errorf("%w: %w", errSessionPoisoned, s.withStderr(err))
	}

	return parseEnvelope(s.stdout.Bytes(), s.stderr.String())
}

func (s *reactorSession) evalWithStack(ctx context.Context, code, filename string) error {
	s.resetIO()

	wrapped := fmt.Sprintf(`
try {
  globalThis.eval(%s + "\n//# sourceURL=%s");
} catch (e) {
  std.err.puts(String(e && e.stack ? e.stack : e) + "\n");
  std.err.flush();
  throw e;
}
`, strconv.Quote(code), filename)

	if err := s.js.EvalWithFilename(ctx, wrapped, filename, false); err != nil {
		return s.withStderr(err)
	}
	return nil
}

func (s *reactorSession) withStderr(err error) error {
	if msg := s.stderr.String(); msg != "" {
		return fmt.Errorf("%w:\n%s", err, msg)
	}
	return err
}

func (s *reactorSession) resetIO() {
	s.stdout.Reset()
	s.stderr.Reset()
}

func (s *reactorSession) close(ctx context.Context) error {
	if s.js != nil {
		_ = s.js.Close(ctx)
		s.js = nil
	}
	if s.wasmRT != nil {
		err := s.wasmRT.Close(ctx)
		s.wasmRT = nil
		return err
	}
	return nil
}

func parseEnvelope(stdout []byte, stderr string) (string, error) {
	idx := bytes.LastIndex(stdout, []byte(resultPrefix))
	if idx == -1 {
		if stderr != "" {
			return "", fmt.Errorf("%w: missing render output (stderr: %s)", errSessionPoisoned, stderr)
		}
		return "", fmt.Errorf("%w: missing render output", errSessionPoisoned)
	}

	raw := bytes.TrimSpace(stdout[idx+len(resultPrefix):])
	var env renderEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return "", fmt.Errorf("%w: decode render envelope: %w", errSessionPoisoned, err)
	}
	if !env.OK {
		// Normal JS throw or rejected Promise: the runtime itself is healthy.
		return "", fmt.Errorf("%s", env.Error)
	}
	return env.HTML, nil
}
