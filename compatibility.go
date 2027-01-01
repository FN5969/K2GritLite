package main

// Static compatibility checks only: no game DLL is loaded into the helper.
import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func link4(v string) bool { return v == "1.3.0" || v == "1.3.1" || v == "1.3.2" }

// The launcher stores online 1 in k2xpc.cfg. Never switch that setting
// on the player's behalf. The ABI-4 adapter repeats the check at game attach,
// after the launcher has had an opportunity to set KZ_NET itself.
func offlineCheck(game string) error {
	const message = "K2 Grit Lite is for offline play. Turn off ONLINE in the original K2XPC launcher, or use Original."
	if os.Getenv("KZ_NET") != "" {
		return errors.New(message)
	}
	f, e := os.Open(filepath.Join(game, "k2xpc.cfg"))
	if os.IsNotExist(e) {
		return nil
	}
	if e != nil {
		return fmt.Errorf("Could not check the K2XPC launcher settings: %w", e)
	}
	defer f.Close()
	data, e := io.ReadAll(io.LimitReader(f, 131073))
	if e != nil || len(data) > 131072 {
		return errors.New("Could not check the K2XPC launcher settings. Use Original.")
	}
	for _, line := range strings.Split(strings.TrimPrefix(string(data), "\ufeff"), "\n") {
		fields := strings.Fields(line)
		if len(fields) >= 2 && fields[0] == "online" && fields[1] == "1" {
			return errors.New(message)
		}
	}
	return nil
}

// Export names are read from the PE export directory, not arbitrary strings.
// Every RVA is checked against the section's file-backed range.
func exportRVA(f *pe.File, rva, n uint32) ([]byte, error) {
	if n > 1<<20 {
		return nil, errors.New("oversized PE data")
	}
	for _, s := range f.Sections {
		if rva >= s.VirtualAddress {
			off := rva - s.VirtualAddress
			if off <= s.Size && n <= s.Size-off {
				b := make([]byte, n)
				_, e := s.ReadAt(b, int64(off))
				return b, e
			}
		}
	}
	return nil, errors.New("invalid PE export address")
}
func exportName(f *pe.File, rva uint32) (string, error) {
	for _, s := range f.Sections {
		if rva >= s.VirtualAddress {
			off := rva - s.VirtualAddress
			if off < s.Size {
				b, e := exportRVA(f, rva, min(512, s.Size-off))
				if e != nil {
					return "", e
				}
				i := bytes.IndexByte(b, 0)
				if i <= 0 {
					return "", errors.New("invalid PE export name")
				}
				return string(b[:i]), nil
			}
		}
	}
	return "", errors.New("invalid PE export name address")
}
func peExports(f *pe.File) (map[string]bool, error) {
	h, ok := f.OptionalHeader.(*pe.OptionalHeader64)
	if !ok || f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 || h.NumberOfRvaAndSizes < 1 {
		return nil, errors.New("not x64 PE")
	}
	d := h.DataDirectory[0]
	if d.VirtualAddress == 0 || d.Size < 40 {
		return nil, errors.New("no PE exports")
	}
	b, e := exportRVA(f, d.VirtualAddress, 40)
	if e != nil {
		return nil, e
	}
	u := binary.LittleEndian.Uint32
	funcs, names := u(b[20:]), u(b[24:])
	if funcs == 0 || names == 0 || names > 4096 || funcs > 4096 {
		return nil, errors.New("invalid PE export count")
	}
	ar, e := exportRVA(f, u(b[32:]), names*4)
	if e != nil {
		return nil, e
	}
	ord, e := exportRVA(f, u(b[36:]), names*2)
	if e != nil {
		return nil, e
	}
	fun, e := exportRVA(f, u(b[28:]), funcs*4)
	if e != nil {
		return nil, e
	}
	result := map[string]bool{}
	for i := uint32(0); i < names; i++ {
		idx := uint32(binary.LittleEndian.Uint16(ord[i*2:]))
		if idx >= funcs || u(fun[idx*4:]) == 0 {
			return nil, errors.New("invalid PE export ordinal")
		}
		name, e := exportName(f, u(ar[i*4:]))
		if e != nil {
			return nil, e
		}
		result[name] = true
	}
	return result, nil
}
func callbackNames(v4 bool) []string {
	names := []string{"kz_game_link"}
	paths := []string{"native/callbacks.inc"}
	if v4 {
		paths = append(paths, "native/callbacks_v4.inc")
	}
	for _, path := range paths {
		b, e := files.ReadFile(path)
		if e != nil {
			panic(e)
		} // embedded, verified at build/test time
		for _, line := range strings.Fields(string(b)) {
			_, n, ok := strings.Cut(line, "(")
			if !ok || !strings.HasSuffix(n, ")") {
				panic("invalid embedded callback list")
			}
			names = append(names, "?"+strings.TrimSuffix(n, ")")+"@@YAXAEIAUPPUContext@@PEAE@Z")
		}
	}
	return names
}
func verifyModule(path string, v4 bool) error {
	f, e := pe.Open(path)
	if e != nil {
		return e
	}
	defer f.Close()
	ex, e := peExports(f)
	if e != nil {
		return e
	}
	for _, name := range callbackNames(v4) {
		if !ex[name] {
			return fmt.Errorf("missing game module export %s", name)
		}
	}
	return nil
}
