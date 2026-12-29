package filesystemtools

import (
	rootfs "github.com/tchx-dev/host-mcp/internal/filesystem/root"
)

type ApplyPatchInput struct {
	Path string `json:"path"`
	Old  string `json:"old_text"`
	New  string `json:"new_text"`
}

const ApplyPatchName = "apply_patch"
const ApplyPatchDescription = "Replace exactly one occurrence of old_text in a file."

func ApplyPatch(f *rootfs.FS, i ApplyPatchInput) (any, error) {
	return ok(f.Patch(i.Path, i.Old, i.New))
}
