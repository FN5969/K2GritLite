//go:build linux

// Platform stubs for unit tests only. Never compiled into the Windows release.
package main

import "os"

func newBlock(label string, magic int) (*Block, error) {
	b := &Block{label, new([8]uint32), func() {}}
	b.put(0, magic)
	return b, nil
}
func previousGame(dir string) string { return "" }
func gameClosed() error              { return nil }
func lockFile(f *os.File) error      { return nil }
func chooseGame() string             { return "" }
func openFile(path string) error     { return nil }
func browser(url string) error       { return nil }
func alert(v string)                 {}
func probe(dir string) (bool, error) { return false, nil }
func checkVulkan() bool              { return false }
