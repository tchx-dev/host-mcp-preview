package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
)

type ListDirectoryInput struct {
	Path string `json:"path"`
}

const ListDirectoryName = "list_directory"
const ListDirectoryDescription = "List directory entries relative to filesystem root."

func ListDirectory(f *rootfs.FS, i ListDirectoryInput) (any, error) { return f.List(i.Path) }
