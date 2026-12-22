package inertiautil

import (
	"io"
	"io/fs"
	"path"
	"time"
)

func FS(data string) fs.FS {
	return fsfn(func(name string) fs.File {
		info := info{name: name, data: []byte(data)}
		return &file{info: info}
	})
}

type fsfn func(name string) fs.File

func (fn fsfn) Open(name string) (fs.File, error) { return fn(name), nil }

type file struct {
	cursor int
	info   info
}

func (f *file) Stat() (fs.FileInfo, error) { return f.info, nil }
func (f *file) Close() error               { return nil }
func (f *file) Read(dst []byte) (int, error) {
	dsti := 0

	src := f.info.data
	srci := f.cursor

	i := 0
	for srci+i < len(src) && dsti+i < len(dst) {
		dst[dsti+i] = f.info.data[srci+i]
		i++
	}

	if i == 0 {
		return 0, io.EOF
	}

	f.cursor += i
	return i, nil
}

type info struct {
	name string
	data []byte
}

func (i info) Name() string       { return path.Base(i.name) }
func (i info) Size() int64        { return int64(len(i.data)) }
func (i info) Mode() fs.FileMode  { return 0o444 }
func (i info) ModTime() time.Time { return time.Time{} }
func (i info) IsDir() bool        { return false }
func (i info) Sys() any           { return nil }
