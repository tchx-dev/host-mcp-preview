package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
)

type SearchFilesInput struct {
	Path  string `json:"path,omitempty"`
	Query string `json:"query"`
}

const SearchFilesName = "search_files"
const SearchFilesDescription = "Search paths and text for a literal query."

func SearchFiles(f *rootfs.FS, i SearchFilesInput) (any, error) { return f.Search(i.Path, i.Query) }
