package main

import (
	"bytes"
	"debug/pe"
	"encoding/binary"
	"os"
	"strings"
	"testing"
)

func TestNativePayload(t *testing.T) {
	for _, name := range []string{"K2GritCamera.dll", "K2GritLayer.dll"} {
		data, e := files.ReadFile("payload/" + name)
		must(t, e)
		f, e := pe.NewFile(bytes.NewReader(data))
		must(t, e)
		if f.Machine != pe.IMAGE_FILE_MACHINE_AMD64 {
			t.Fatal(name)
		}
		imports, e := f.ImportedSymbols()
		must(t, e)
		if len(imports) == 0 {
			t.Fatal(name, "missing import table")
		}
		for _, n := range imports {
			if !strings.HasSuffix(strings.ToLower(n), ":kernel32.dll") {
				t.Fatal(n)
			}
		}
		if name == "K2GritCamera.dll" {
			list, e := os.ReadFile("native/callbacks.inc")
			must(t, e)
			found := 0
			for _, line := range strings.Fields(string(list)) {
				_, id, ok := strings.Cut(line, "(")
				if !ok || !bytes.Contains(data, []byte("?"+strings.TrimSuffix(id, ")")+"@@YAXAEIAUPPUContext@@PEAE@Z\x00")) {
					t.Fatal(line)
				}
				found++
			}
			if found != 53 || !bytes.Contains(data, []byte("kz_game_link\x00")) {
				t.Fatal("adapter ABI")
			}
		}
	}
}

// Optional release check. Supply both original executables locally.
// The four 1.1.3 shaders must match both 1.1.2 and the layer catalog.
func TestReleaseShaders(t *testing.T) {
	a, b := os.Getenv("K2XPC_112"), os.Getenv("K2XPC_113")
	if a == "" || b == "" {
		t.Skip("Set K2XPC_112 and K2XPC_113 for the release check.")
	}
	old, e := os.ReadFile(a)
	must(t, e)
	cur, e := os.ReadFile(b)
	must(t, e)
	layer, e := files.ReadFile("payload/K2GritLayer.dll")
	must(t, e)
	if known[digest(old)] != "1.1.2" || known[digest(cur)] != "1.1.3" {
		t.Fatal("Unknown release file")
	}
	for _, cb := range []string{"?kz_guest_us@@YA_KXZ", "?sub_00082290@@YAXAEIAUPPUContext@@PEAE@Z"} {
		if !bytes.Contains(cur, []byte(cb)) {
			t.Fatal(cb)
		}
	}
	for _, part := range [][2]int{{0x3a5f10, 62112}, {0x3bf7f0, 29040}, {0x3bbcc0, 2324}, {0x3bc5e0, 4368}} {
		block := old[part[0] : part[0]+part[1]]
		if bytes.Count(cur, block) != 1 {
			t.Fatalf("Changed shader at %x", part[0])
		}
		var h uint64 = 14695981039346656037
		for i := 0; i < len(block); i += 4 {
			h = (h ^ uint64(binary.LittleEndian.Uint32(block[i:]))) * 1099511628211
		}
		if !bytes.Contains(layer, binary.LittleEndian.AppendUint64(nil, h)) {
			t.Fatalf("Unknown shader at %x", part[0])
		}
	}
}
