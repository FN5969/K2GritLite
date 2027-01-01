package main

import (
	"bytes"
	"crypto/rand"
	"crypto/sha256"
	"embed"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"unicode/utf8"
)

//go:embed schema.json web/* payload/K2Grit.json payload/K2GritLayer.dll payload/K2GritCamera.dll native/callbacks.inc native/callbacks_v4.inc
var files embed.FS

type Profile map[string]any
type State struct {
	Current Profile            `json:"current"`
	Saved   map[string]Profile `json:"saved"`
	Height  int                `json:"height"`
	Guard   bool               `json:"guard"`
	FxOnly  bool               `json:"fxonly"`
}
type Book struct {
	State
	Undo []State `json:"undo"`
	Redo []State `json:"redo"`
}

var schema struct {
	Controls        map[string][3]int
	Options         map[string][]int
	Presets         map[string]Profile
	Actions, Optics []string
}

func init() {
	data, err := files.ReadFile("schema.json")
	if err != nil {
		panic(err)
	}
	if err = json.Unmarshal(data, &schema); err != nil {
		panic(err)
	}
}
func token() string {
	var b [24]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}
func digest(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func atomicFile(path string, b []byte) error {
	dir := filepath.Dir(path)
	if e := os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	f, e := os.CreateTemp(dir, ".grit-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	return os.Rename(f.Name(), path)
}
func writeJSON(path string, v any) error {
	b, e := json.MarshalIndent(v, "", "  ")
	if e != nil {
		return e
	}
	return atomicFile(path, b)
}
func readJSON(path string, v any) error {
	b, e := os.ReadFile(path)
	if e != nil {
		return e
	}
	return json.Unmarshal(bytes.TrimPrefix(b, []byte{239, 187, 191}), v)
}
func asInt(v any) (int, bool) {
	n, ok := v.(float64)
	return int(n), ok && float64(int(n)) == n
}
func (p Profile) n(k string) int   { n, _ := asInt(p[k]); return n }
func (p Profile) on(k string) bool { return p.n(k) != 0 }
func (p Profile) dynamic() bool {
	if p.on("optics") {
		for _, k := range schema.Actions {
			if p.on(k) {
				return true
			}
		}
	}
	return false
}
func (p Profile) validate(legacy bool) error {
	def := schema.Presets["base"]
	if legacy {
		for _, k := range []string{"dof_edge", "dof_aim", "dof_mix", "neutral"} {
			delete(p, k)
		}
		for k, v := range def {
			if _, ok := p[k]; !ok && (slices.Contains(schema.Optics, k) || slices.Contains([]string{"film_amount", "film_size", "film_light", "film_rate", "compensation", "angle"}, k)) && p != nil {
				p[k] = v
			}
		}
	}
	if len(p) != len(def) {
		return errors.New("Incomplete profile.")
	}
	for k := range def {
		v, exists := p[k]
		n, ok := asInt(v)
		if opts, choice := schema.Options[k]; choice {
			if exists && (v == nil || ok && slices.Contains(opts, n)) {
				continue
			}
		} else if limits := schema.Controls[k]; ok && n >= limits[0] && n <= limits[2] {
			continue
		}
		return fmt.Errorf("Invalid value for %s.", k)
	}
	return nil
}
func validName(s string) bool {
	return strings.TrimSpace(s) != "" && utf8.RuneCountInString(s) <= 32 && s != "__proto__" && s != "prototype" && s != "constructor"
}
func (st *State) validate(legacy bool) error {
	if st.Height < 0 || st.Height > 15 {
		return errors.New("Choose a height from 0 to 15 cm.")
	}
	if st.Saved == nil {
		st.Saved = map[string]Profile{}
	}
	if len(st.Saved) > 24 {
		return errors.New("You can save up to 24 profiles.")
	}
	for k, p := range st.Saved {
		if !validName(k) {
			return errors.New("Choose a profile name of up to 32 characters.")
		}
		if e := p.validate(legacy); e != nil {
			return e
		}
	}
	return st.Current.validate(legacy)
}
func defaults() State {
	return State{Current: maps.Clone(schema.Presets["grit"]), Saved: map[string]Profile{}, Guard: true}
}
func (st State) clone() State {
	st.Current = maps.Clone(st.Current)
	st.Saved = maps.Clone(st.Saved)
	return st
}
func last20(a []State) []State { return a[max(0, len(a)-20):] }
func loadBook(dir string) (Book, error) {
	start := Book{State: defaults()}
	for _, name := range []string{"profile18", "profile17", "profile16", "profile15", "profile14", "profile13", "profile"} {
		var b Book
		b.Guard = true
		if name != "profile17" && name != "profile18" {
			for _, cam := range []string{"camera15.json", "camera.json"} {
				var c struct {
					Height int
					Guard  bool
				}
				c.Guard = true
				if readJSON(filepath.Join(dir, cam), &c) == nil && c.Height >= 0 && c.Height <= 15 {
					b.Height = c.Height
					b.Guard = c.Guard
					break
				}
			}
		}
		err := readJSON(filepath.Join(dir, name+".json"), &b)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return start, err
		}
		b.Undo, b.Redo = last20(b.Undo), last20(b.Redo)
		for _, states := range [][]State{{b.State}, b.Undo, b.Redo} {
			for i := range states {
				if e := states[i].validate(name != "profile17" && name != "profile18"); e != nil {
					return start, e
				}
			}
		}
		if b.Saved == nil {
			b.Saved = map[string]Profile{}
		}
		return b, nil
	}
	return start, nil
}
func (s *Studio) store(b Book) error {
	b.Undo, b.Redo = last20(b.Undo), last20(b.Redo)
	if e := writeJSON(filepath.Join(s.dir, "profile18.json"), b); e != nil {
		return e
	}
	s.book = b
	s.work = b.State.clone()
	s.revision++
	return nil
}
func (s *Studio) commit(n State) error {
	if e := n.validate(false); e != nil {
		return e
	}
	b := s.book
	if !reflect.DeepEqual(n, b.State) {
		b.Undo = append(b.Undo, b.State)
		b.Redo = nil
		b.State = n
	}
	return s.store(b)
}
func (s *Studio) history(redo bool) error {
	b := s.book
	from, to := &b.Undo, &b.Redo
	if redo {
		from, to = to, from
	}
	i := len(*from) - 1
	if i < 0 {
		return errors.New("No further history.")
	}
	*to = append(*to, b.State)
	b.State = (*from)[i]
	*from = (*from)[:i]
	return s.store(b)
}
