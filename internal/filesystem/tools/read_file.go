package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
)

type ReadFileInput struct {
	Path string `json:"path"`
}

const ReadFileName = "read_file"
const ReadFileDescription = "Read a UTF-8 file up to 1 MiB."

func ReadFile(f *rootfs.FS, i ReadFileInput) (any, error) {
	v, e := f.Read(i.Path)
	return map[string]string{"content": v}, e
}
