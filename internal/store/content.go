package store

import (
	"fmt"
	"os"

	"github.com/go-git/go-billy/v5"
	pkg "github.com/joaquinrovira/notes/internal"
	"github.com/joaquinrovira/notes/internal/config"
	"github.com/joaquinrovira/notes/internal/store/filesystem"
	"github.com/joaquinrovira/notes/internal/store/git"
)

type Filesystem interface {
	OpenFile(filename string, flag int, perm os.FileMode) (billy.File, error)
	ReadDir(path string) ([]os.FileInfo, error)
	Stat(filename string) (os.FileInfo, error)
}

func FromGit(ctx pkg.Context) (Filesystem, error) {
	user := config.OrDefault(ctx.Config, "GIT_USER", "git")
	token := config.OrZero(ctx.Config, "GIT_TOKEN")
	url, err := config.Require(ctx.Config, "GIT_URL")
	if err != nil {
		return nil, err
	}

	fs, err := git.New(ctx, url, git.WithBasicAuth(user, token))
	if err != nil {
		return nil, fmt.Errorf("git content: %w", err)
	}

	return fs, nil
}

func FromFS(cfg config.Config) (Filesystem, error) {
	dir := "."
	if path, ok := cfg.String("STORE_FS_PATH"); ok {
		dir = path
	}

	fs, err := filesystem.New(dir)
	if err != nil {
		return nil, fmt.Errorf("fs store: %w", err)
	}
	return fs, nil
}
