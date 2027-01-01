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
			got, e := peExports(f)
			must(t, e)
			if len(callbackNames(false)) != 54 || len(callbackNames(true)) != 80 {
				t.Fatal("callback count")
			}
			for _, cb := range callbackNames(true) {
				if !got[cb] {
					t.Fatalf("missing actual PE export %s", cb)
				}
			}
			if len(got) != 80 {
				t.Fatalf("unexpected export count %d", len(got))
			}
		}
	}
}

// Optional release check. Supply the official 1.1.2 executable as a
// reference and any of 1.1.3, 1.3.0, 1.3.1 or 1.3.2 to check. No code is executed.
func TestReleaseShaders(t *testing.T) {
	a := os.Getenv("K2XPC_112")
	if a == "" {
		t.Skip("Set K2XPC_112 and one or more K2XPC_113/130/131/132 paths.")
	}
	old, e := os.ReadFile(a)
	must(t, e)
	if known[digest(old)] != "1.1.2" {
		t.Fatal("unknown reference")
	}
	layer, e := files.ReadFile("payload/K2GritLayer.dll")
	must(t, e)
	for _, v := range []struct{ env, version string }{{"K2XPC_113", "1.1.3"}, {"K2XPC_130", "1.3.0"}, {"K2XPC_131", "1.3.1"}, {"K2XPC_132", "1.3.2"}} {
		path := os.Getenv(v.env)
		if path == "" {
			continue
		}
		t.Run(v.version, func(t *testing.T) {
			cur, e := os.ReadFile(path)
			must(t, e)
			if known[digest(cur)] != v.version {
				t.Fatal("Unknown release file")
			}
			// The Windows host must export the two local visual adapter helpers.
			f, e := pe.NewFile(bytes.NewReader(cur))
			must(t, e)
			ex, e := peExports(f)
			must(t, e)
			for _, cb := range []string{"?kz_guest_us@@YA_KXZ", "?sub_00082290@@YAXAEIAUPPUContext@@PEAE@Z"} {
				if !ex[cb] {
					t.Fatal(cb)
				}
			}
			// Each delay-loaded callback is present in the official executable.
			for _, cb := range callbackNames(link4(v.version)) {
				if !bytes.Contains(cur, append([]byte(cb), 0)) {
					t.Fatal("missing host import", cb)
				}
			}
			parts := [][2]int{{0x3a5f10, 62112}, {0x3bf7f0, 29040}, {0x3bbcc0, 2324}, {0x3bc5e0, 4368}}
			if v.version == "1.3.2" {
				parts = parts[:2]
			}
			for _, part := range parts {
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
				t.Logf("shader %d bytes, file offset 0x%x, fingerprint %016x", part[1], bytes.Index(cur, block), h)
			}
			if v.version == "1.3.2" {
				for _, p := range []struct {
					off, n int
					hash   uint64
				}{{0x7300c0, 2500, 0xee20a108bafcd9ec}, {0x730a90, 4560, 0xac79c1e0055382e8}} {
					block := cur[p.off : p.off+p.n]
					var h uint64 = 14695981039346656037
					for i := 0; i < len(block); i += 4 {
						h = (h ^ uint64(binary.LittleEndian.Uint32(block[i:]))) * 1099511628211
					}
					if h != p.hash || bytes.Count(cur, block) != 1 || !bytes.Contains(layer, binary.LittleEndian.AppendUint64(nil, h)) {
						t.Fatal("unrecognized new gamma shader", p.off)
					}
					t.Logf("gamma display shader %d bytes, file offset 0x%x, fingerprint %016x", p.n, p.off, h)
				}
			}
		})
	}
}
