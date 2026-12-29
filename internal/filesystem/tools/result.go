package filesystemtools

func ok(e error) (any, error) { return map[string]bool{"ok": e == nil}, e }
