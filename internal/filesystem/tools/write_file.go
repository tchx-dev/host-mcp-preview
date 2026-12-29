package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
)

type WriteFileInput struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

const WriteFileName = "write_file"
const WriteFileDescription = "Create or overwrite a file."

func WriteFile(f *rootfs.FS, i WriteFileInput) (any, error) {
	return ok(f.Write(i.Path, i.Content))
}
