package root

import (
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

type FS struct{ root *os.Root }

func Open(path string) (*FS, error) {
	r, e := os.OpenRoot(path)
	if e != nil {
		return nil, e
	}
	return &FS{r}, nil
}
func (f *FS) Close() error { return f.root.Close() }

type Entry struct {
	Name      string `json:"name"`
	Directory bool   `json:"directory"`
}

func (f *FS) List(path string) ([]Entry, error) {
	if path == "" {
		path = "."
	}
	d, e := f.root.Open(path)
	if e != nil {
		return nil, e
	}
	defer d.Close()
	entries, e := d.ReadDir(1001)
	if e != nil && e != io.EOF {
		return nil, e
	}
	if len(entries) > 1000 {
		return nil, fmt.Errorf("directory exceeds 1000 entries")
	}
	out := []Entry{}
	for _, v := range entries {
		out = append(out, Entry{v.Name(), v.IsDir()})
	}
	return out, nil
}
func (f *FS) Read(path string) (string, error) {
	h, e := f.root.Open(path)
	if e != nil {
		return "", e
	}
	defer h.Close()
	st, e := h.Stat()
	if e != nil {
		return "", e
	}
	if !st.Mode().IsRegular() {
		return "", fmt.Errorf("not a regular file")
	}
	b, e := io.ReadAll(io.LimitReader(h, 1048577))
	if len(b) > 1048576 {
		return "", fmt.Errorf("file exceeds 1 MiB")
	}
	return string(b), e
}
func (f *FS) Write(path, content string) error {
	if len(content) > 1048576 {
		return fmt.Errorf("content exceeds 1 MiB")
	}
	if !filepath.IsLocal(path) || path == "." {
		return fmt.Errorf("invalid path")
	}
	if e := f.root.MkdirAll(filepath.Dir(path), 0750); e != nil {
		return e
	}
	if st, e := f.root.Stat(path); e == nil && !st.Mode().IsRegular() {
		return fmt.Errorf("not a regular file")
	}
	return f.root.WriteFile(path, []byte(content), 0640)
}
func (f *FS) Patch(path, old, new string) error {
	if old == "" {
		return fmt.Errorf("empty search")
	}
	s, e := f.Read(path)
	if e != nil {
		return e
	}
	if strings.Count(s, old) != 1 {
		return fmt.Errorf("search must match exactly once")
	}
	return f.Write(path, strings.Replace(s, old, new, 1))
}

type Match struct {
	Path string `json:"path"`
	Line int    `json:"line,omitempty"`
	Text string `json:"text,omitempty"`
}

func (f *FS) Search(path, query string) ([]Match, error) {
	if path == "" {
		path = "."
	}
	if query == "" {
		return nil, fmt.Errorf("empty query")
	}
	out := []Match{}
	visited := 0
	e := fs.WalkDir(f.root.FS(), path, func(p string, d fs.DirEntry, e error) error {
		if e != nil {
			return e
		}
		visited++
		if visited > 10000 || len(out) >= 100 {
			return fs.SkipAll
		}
		if d.IsDir() {
			if d.Name() == ".git" {
				return fs.SkipDir
			}
			return nil
		}
		if !d.Type().IsRegular() {
			return nil
		}
		if strings.Contains(p, query) {
			out = append(out, Match{Path: p})
		}
		s, e := f.Read(p)
		if e != nil || strings.ContainsRune(s, 0) {
			return nil
		}
		for i, l := range strings.Split(s, "\n") {
			if strings.Contains(l, query) {
				if len(l) > 512 {
					l = l[:512]
				}
				out = append(out, Match{p, i + 1, l})
				if len(out) >= 100 {
					return fs.SkipAll
				}
			}
		}
		return nil
	})
	return out, e
}
