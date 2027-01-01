package main

import (
	"context"
	"encoding/binary"
	"errors"
	"golang.org/x/sys/windows"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"time"
	"unicode/utf16"
	"unsafe"
)

func wide(v string) *uint16   { p, _ := windows.UTF16PtrFromString(v); return p }
func alert(v string)          { windows.MessageBox(0, wide(v), wide("K2 Grit Lite 1.8.1"), 0x10010) }
func openFile(v string) error { return windows.ShellExecute(0, wide("open"), wide(v), nil, nil, 1) }
func browser(url string) error {
	for _, base := range []string{"ProgramFiles(x86)", "ProgramFiles", "LOCALAPPDATA"} {
		dir := os.Getenv(base)
		if !filepath.IsAbs(dir) {
			continue
		}
		for _, exe := range []string{"Microsoft/Edge/Application/msedge.exe", "Google/Chrome/Application/chrome.exe"} {
			app := filepath.Join(dir, exe)
			if _, err := os.Stat(app); err != nil {
				continue
			}
			cmd := exec.Command(app, "--app="+url, "--window-size=1210,885", "--no-first-run")
			if cmd.Start() == nil {
				go cmd.Wait()
				return nil
			}
		}
	}
	return openFile(url)
}
func previousGame(dir string) string {
	for _, name := range []string{"game16.txt", "game15.txt", "game14.txt", "game13.txt", "game.txt"} {
		b, e := os.ReadFile(filepath.Join(dir, name))
		if e != nil || len(b)%2 != 0 || len(b) > 65536 {
			continue
		}
		var units []uint16
		for i := 0; i < len(b); i += 2 {
			units = append(units, binary.LittleEndian.Uint16(b[i:]))
		}
		path := strings.Trim(string(utf16.Decode(units)), "\x00\ufeff")
		if filepath.IsAbs(path) && strings.EqualFold(filepath.Base(path), "K2XPC.exe") {
			return filepath.Dir(path)
		}
	}
	return ""
}
func lockFile(f *os.File) error {
	return windows.LockFileEx(windows.Handle(f.Fd()), windows.LOCKFILE_EXCLUSIVE_LOCK|windows.LOCKFILE_FAIL_IMMEDIATELY, 0, 1, 0, &windows.Overlapped{})
}
func chooseGame() string {
	// OPENFILENAMEW. Keep the dialog on one OS thread.
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	type dialog struct {
		Size                           uint32
		Owner, Inst                    uintptr
		Filter, Custom                 *uint16
		NCustom, Index                 uint32
		File                           *uint16
		Max                            uint32
		Title                          *uint16
		NTitle                         uint32
		Start, Caption                 *uint16
		Flags                          uint32
		Offset, ExtOffset              uint16
		Ext                            *uint16
		Data, Hook, Template, Reserved uintptr
		Reserved1, FlagsEx             uint32
	}
	var buf [32768]uint16
	flt := utf16.Encode([]rune("K2XPC.exe\x00K2XPC.exe\x00\x00"))
	o := dialog{Filter: &flt[0], File: &buf[0], Max: uint32(len(buf)), Caption: wide("Choose K2XPC.exe"), Flags: 0x80000 | 0x1000 | 0x800 | 8}
	o.Size = uint32(unsafe.Sizeof(o))
	r, _, _ := windows.NewLazySystemDLL("comdlg32.dll").NewProc("GetOpenFileNameW").Call(uintptr(unsafe.Pointer(&o)))
	runtime.KeepAlive(&o)
	if r == 0 {
		return ""
	}
	path := windows.UTF16ToString(buf[:])
	if !strings.EqualFold(filepath.Base(path), "K2XPC.exe") {
		return ""
	}
	return filepath.Dir(path)
}
func gameClosed() error {
	snap, e := windows.CreateToolhelp32Snapshot(windows.TH32CS_SNAPPROCESS, 0)
	if e != nil {
		return e
	}
	defer windows.CloseHandle(snap)
	var p windows.ProcessEntry32
	p.Size = uint32(unsafe.Sizeof(p))
	for e = windows.Process32First(snap, &p); e == nil; e = windows.Process32Next(snap, &p) {
		if strings.EqualFold(windows.UTF16ToString(p.ExeFile[:]), "K2XPC.exe") {
			return errors.New("Close K2XPC first and select Check again.")
		}
	}
	if e != windows.ERROR_NO_MORE_FILES {
		return e
	}
	return nil
}
func newBlock(label string, magic int) (*Block, error) {
	name := "Local\\K2Grit" + label + "-" + token()
	h, e := windows.CreateFileMapping(windows.InvalidHandle, nil, windows.PAGE_READWRITE, 0, 32, wide(name))
	if e != nil {
		if h != 0 {
			windows.CloseHandle(h)
		}
		return nil, e
	}
	addr, e := windows.MapViewOfFile(h, windows.FILE_MAP_READ|windows.FILE_MAP_WRITE, 0, 0, 32)
	if e != nil {
		windows.CloseHandle(h)
		return nil, e
	}
	b := &Block{name, (*[8]uint32)(unsafe.Pointer(addr)), func() { windows.UnmapViewOfFile(addr); windows.CloseHandle(h) }}
	b.put(0, magic)
	return b, nil
}

// Probe the Vulkan loader out of process, using the same private layer path
// and executable as the subsequent launch. No changes to the parent environment.
func checkVulkan() bool {
	proc := windows.NewLazySystemDLL("vulkan-1.dll").NewProc("vkEnumerateInstanceLayerProperties")
	if proc.Find() != nil {
		return false
	}
	var n uint32
	rc, _, _ := proc.Call(uintptr(unsafe.Pointer(&n)), 0)
	if rc != 0 || n == 0 || n > 4096 {
		return false
	}
	type layer struct {
		Name          [256]byte
		Spec, Version uint32
		Description   [256]byte
	}
	a := make([]layer, n)
	rc, _, _ = proc.Call(uintptr(unsafe.Pointer(&n)), uintptr(unsafe.Pointer(&a[0])))
	if rc != 0 {
		return false
	}
	for i := range a {
		if windows.ByteSliceToString(a[i].Name[:]) == layerName {
			return true
		}
	}
	return false
}
func probe(dir string) (bool, error) {
	if windows.GetCurrentProcessToken().IsElevated() {
		return false, errors.New("Run Lite as a regular user.")
	}
	path, err := os.Executable()
	if err != nil {
		return false, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	for _, fallback := range []bool{false, true} {
		cmd := exec.CommandContext(ctx, path, "--probe")
		cmd.SysProcAttr = &syscall.SysProcAttr{CreationFlags: windows.CREATE_NO_WINDOW}
		cmd.Env = environment(dir, fallback)
		if cmd.Run() == nil {
			return fallback, nil
		}
	}
	return false, errors.New("Vulkan did not find the embedded effects. Check the graphics driver and run Lite without elevation.")
}
