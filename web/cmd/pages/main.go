package main

import (
	"bytes"
	"flag"
	"fmt"
	"go/format"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"unicode"
)

type page struct{ ident, name string }

func main() {
	dir := flag.String("dir", "", "pages directory (defaults to cwd)")
	out := flag.String("out", "pages.go", "output Go file path")
	flag.Parse()

	if err := run(*dir, *out); err != nil {
		fmt.Fprintf(os.Stderr, "pages: %v\n", err)
		os.Exit(1)
	}
}

func run(pagesDir, outFile string) error {
	if pagesDir == "" {
		cwd, err := os.Getwd()
		if err != nil {
			return fmt.Errorf("getwd: %w", err)
		}
		pagesDir = cwd
	}

	pages, err := collectPages(pagesDir)
	if err != nil {
		return err
	}

	var b bytes.Buffer
	b.WriteString("// Code generated automatically; DO NOT EDIT.\n\npackage web\n\ntype Page string\n\nconst (\n")
	for _, p := range pages {
		fmt.Fprintf(&b, "\t%s Page = %q\n", p.ident, p.name)
	}
	b.WriteString(")\n\nvar AllPages = map[Page]struct{}{\n")
	for _, p := range pages {
		fmt.Fprintf(&b, "\t%s: {},\n", p.ident)
	}
	b.WriteString("}\n")

	src, err := format.Source(b.Bytes())
	if err != nil {
		return fmt.Errorf("format: %w", err)
	}

	if prev, err := os.ReadFile(outFile); err == nil && bytes.Equal(prev, src) {
		return nil
	}
	return os.WriteFile(outFile, src, 0o644)
}

func collectPages(dir string) ([]page, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, err := filepath.Rel(dir, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		if !strings.HasSuffix(rel, ".tsx") ||
			strings.HasSuffix(rel, ".test.tsx") ||
			strings.HasSuffix(rel, ".d.ts") {
			return nil
		}
		for _, seg := range strings.Split(rel, "/") {
			if strings.HasPrefix(seg, "_") {
				return nil
			}
		}
		paths = append(paths, rel)
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("walk %s: %w", dir, err)
	}

	out := make([]page, len(paths))
	for i, rel := range paths {
		name := strings.TrimSuffix(rel, ".tsx")
		out[i] = page{ident: pageIdent(name), name: name}
	}

	slices.SortFunc(out, func(a, b page) int {
		if c := strings.Compare(strings.ToLower(a.name), strings.ToLower(b.name)); c != 0 {
			return c
		}
		return strings.Compare(a.name, b.name)
	})
	return out, nil
}

func pageIdent(name string) string {
	var b strings.Builder
	b.WriteString("Page")
	upperNext := true
	for _, r := range name {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) {
			upperNext = true
			continue
		}
		if upperNext {
			b.WriteRune(unicode.ToUpper(r))
			upperNext = false
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
