package main

import (
	"golang.org/x/sys/windows"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"unsafe"
)

func TestWindowsMapping(t *testing.T) {
	b, e := newBlock("test", 0x47430102)
	must(t, e)
	defer b.close()
	proc := windows.NewLazySystemDLL("kernel32.dll").NewProc("OpenFileMappingW")
	h, _, e := proc.Call(windows.FILE_MAP_READ, 0, uintptr(unsafe.Pointer(wide(b.name))))
	if h == 0 {
		t.Fatal(e)
	}
	defer windows.CloseHandle(windows.Handle(h))
	mem, e := windows.MapViewOfFile(windows.Handle(h), windows.FILE_MAP_READ, 0, 0, 32)
	must(t, e)
	defer windows.UnmapViewOfFile(mem)
	b.put(1, 11)
	r := (*[8]uint32)(unsafe.Pointer(mem))
	if r[0] != 0x47430102 || r[1] != 11 {
		t.Fatal("view mismatch")
	}
}
func TestWindowsLoad(t *testing.T) {
	dir, e := extract(t.TempDir(), true)
	must(t, e)
	dll, e := windows.LoadDLL(filepath.Join(dir, "k2xpc_game.dll"))
	must(t, e)
	defer dll.Release()
	_, e = dll.FindProc("kz_game_link")
	must(t, e)
	data, e := os.ReadFile("native/callbacks.inc")
	must(t, e)
	for _, line := range strings.Fields(string(data)) {
		_, id, _ := strings.Cut(line, "(")
		_, e = dll.FindProc("?" + strings.TrimSuffix(id, ")") + "@@YAXAEIAUPPUContext@@PEAE@Z")
		must(t, e)
	}
}
