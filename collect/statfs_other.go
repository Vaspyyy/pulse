//go:build !linux

package collect

// statfs is Linux-only: elsewhere /tmp isn't read.
func statfs(string) (Fill, bool) { return Fill{}, false }
