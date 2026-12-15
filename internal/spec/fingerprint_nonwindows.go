//go:build !windows

package spec

func (w inventoryWalk) directoryEntries(path []byte, root bool) error {
	return w.portableDirectoryEntries(path, root)
}
