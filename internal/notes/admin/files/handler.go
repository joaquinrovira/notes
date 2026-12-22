package files

import (
	"net/http"
	"path"
	"sort"
	"strings"
	"sync"
	"time"

	pkg "github.com/joaquinrovira/notes/internal"
	"github.com/joaquinrovira/notes/internal/store"
	"github.com/joaquinrovira/notes/internal/ui/inertiautil"
	"github.com/joaquinrovira/notes/web"
	"github.com/petaki/inertia-go"
)

type Node struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	IsDir    bool   `json:"isDir"`
	Size     int64  `json:"size,omitempty"`
	ModTime  string `json:"modTime"`
	Children []Node `json:"children,omitempty"`
}

type Snapshot struct {
	Root      Node   `json:"root"`
	UpdatedAt string `json:"updatedAt"`
	NextEval  string `json:"nextEval"`
}

type TreeCache struct {
	fs      store.Filesystem
	rootDir string
	ttl     time.Duration

	mu        sync.RWMutex
	snapshot  Snapshot
	expiresAt time.Time
}

func NewTreeCache(fs store.Filesystem, rootDir string, ttl time.Duration) *TreeCache {
	if rootDir == "" {
		rootDir = "/"
	}
	if ttl <= 0 {
		ttl = 5 * time.Minute
	}
	return &TreeCache{
		fs:      fs,
		rootDir: rootDir,
		ttl:     ttl,
	}
}

func (c *TreeCache) Get(forceRefresh bool) (Snapshot, error) {
	now := time.Now().UTC()

	if !forceRefresh {
		c.mu.RLock()
		if !c.expiresAt.IsZero() && now.Before(c.expiresAt) {
			snap := c.snapshot
			c.mu.RUnlock()
			return snap, nil
		}
		c.mu.RUnlock()
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	// Re-check under write lock so concurrent requests don't stampede.
	now = time.Now().UTC()
	if !forceRefresh && !c.expiresAt.IsZero() && now.Before(c.expiresAt) {
		return c.snapshot, nil
	}

	root, err := c.walk(c.rootDir, 0)
	root.Name = "/"
	if err != nil {
		return Snapshot{}, err
	}

	next := now.Add(c.ttl)
	c.snapshot = Snapshot{
		Root:      root,
		UpdatedAt: now.Format(time.RFC3339),
		NextEval:  next.Format(time.RFC3339),
	}
	c.expiresAt = next
	return c.snapshot, nil
}

const maxDepth = 12

func (c *TreeCache) walk(p string, depth int) (Node, error) {
	info, err := c.fs.Stat(p)
	if err != nil {
		return Node{}, err
	}

	cleanPath := path.Clean("/" + strings.TrimPrefix(p, "/"))
	node := Node{
		Name:    info.Name(),
		Path:    cleanPath,
		IsDir:   info.IsDir(),
		Size:    info.Size(),
		ModTime: info.ModTime().UTC().Format(time.RFC3339),
	}
	if node.Name == "" || node.Name == "." {
		node.Name = cleanPath
	}

	if !info.IsDir() || depth >= maxDepth {
		return node, nil
	}

	entries, err := c.fs.ReadDir(p)
	if err != nil {
		return Node{}, err
	}

	sort.Slice(entries, func(i, j int) bool {
		if entries[i].IsDir() != entries[j].IsDir() {
			return entries[i].IsDir()
		}
		return strings.ToLower(entries[i].Name()) < strings.ToLower(entries[j].Name())
	})

	node.Children = make([]Node, 0, len(entries))
	for _, entry := range entries {
		childPath := path.Join(p, entry.Name())
		child, err := c.walk(childPath, depth+1)
		if err != nil {
			continue
		}
		node.Children = append(node.Children, child)
	}
	return node, nil
}

func Handler(ctx pkg.Context, inertia *inertia.Inertia, cache *TreeCache) http.Handler {
	type Props struct {
		Snapshot
		Error string `json:"error,omitempty"`
	}

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		force := r.URL.Query().Get("refresh") == "1"
		snap, err := cache.Get(force)
		if err != nil {
			inertiautil.PageRender(
				inertia,
				web.PageAdminFileTree,
				inertiautil.Constant(Props{Error: "Failed to read filesystem."}),
			).ServeHTTP(w, r)
			return
		}

		inertiautil.PageRender(
			inertia,
			web.PageAdminFileTree,
			inertiautil.Constant(Props{Snapshot: snap}),
		).ServeHTTP(w, r)
	})
}
