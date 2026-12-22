package store

import (
	"os"
	"path"

	"github.com/go-git/go-billy/v5"
)

func Prefixed(s string, fs Filesystem) Filesystem {
	return filesystemfn{
		openFile: func(filename string, flag int, perm os.FileMode) (billy.File, error) {
			return fs.OpenFile(path.Join(s, filename), flag, perm)
		},
		stat: func(filename string) (os.FileInfo, error) {
			return fs.Stat(path.Join(s, filename))
		},
		readDir: func(dir string) ([]os.FileInfo, error) {
			return fs.ReadDir(path.Join(s, dir))
		},
	}
}

type filesystemfn struct {
	openFile func(filename string, flag int, perm os.FileMode) (billy.File, error)
	stat     func(filename string) (os.FileInfo, error)
	readDir  func(path string) ([]os.FileInfo, error)
}

func (f filesystemfn) OpenFile(filename string, flag int, perm os.FileMode) (billy.File, error) {
	return f.openFile(filename, flag, perm)
}

func (f filesystemfn) Stat(filename string) (os.FileInfo, error) {
	return f.stat(filename)
}

func (f filesystemfn) ReadDir(path string) ([]os.FileInfo, error) {
	return f.readDir(path)
}
