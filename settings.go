package main

import (
	"bytes"
	"errors"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type Settings map[string]int
type Session struct{ target, backup, pending string }
type record struct {
	Existed bool   `json:"existed"`
	Backup  string `json:"backup"`
	Applied string `json:"applied"`
}

func session(dir, game string) Session {
	id := digest([]byte(strings.ToLower(filepath.Clean(game))))[:20]
	return Session{filepath.Join(game, "userdata", "port_settings.txt"), filepath.Join(dir, "settings-"+id+".bak"), filepath.Join(dir, "session-"+id+".json")}
}

var pair = regexp.MustCompile(`^[a-zA-Z0-9_]+$`)
var malformed = errors.New("Could not read port_settings.txt. Try Shaders only.")

func parse(b []byte) (Settings, error) {
	x := strings.Fields(strings.TrimPrefix(string(b), "\ufeff"))
	m := Settings{}
	if len(x)%2 != 0 {
		return nil, malformed
	}
	for i := 0; i < len(x); i += 2 {
		n, e := strconv.Atoi(x[i+1])
		if e != nil || !pair.MatchString(x[i]) {
			return nil, malformed
		}
		m[x[i]] = n
	}
	return m, nil
}
func (m Settings) encode() []byte {
	var b bytes.Buffer
	for _, k := range slices.Sorted(maps.Keys(m)) {
		fmt.Fprintf(&b, "%s %d\r\n", k, m[k])
	}
	return b.Bytes()
}
func readSettings(path string) ([]byte, error) {
	for _, f := range []string{filepath.Dir(path), path} {
		st, e := os.Lstat(f)
		if os.IsNotExist(e) {
			return nil, nil
		}
		if e != nil {
			return nil, e
		}
		if st.Mode()&os.ModeSymlink != 0 || f == path && (!st.Mode().IsRegular() || st.Size() > 131072) {
			return nil, malformed
		}
	}
	return os.ReadFile(path)
}
func same(a, b []byte) bool { return (a == nil) == (b == nil) && bytes.Equal(a, b) }
func merge(old, applied, cur []byte) ([]byte, error) {
	if same(cur, applied) || same(old, cur) {
		return old, nil
	}
	if cur == nil {
		return nil, errors.New("Settings moved. The backup has been retained.")
	}
	before, e := parse(old)
	if e != nil {
		return nil, e
	}
	during, e := parse(applied)
	if e != nil {
		return nil, e
	}
	after, e := parse(cur)
	if e != nil {
		return nil, e
	}
	for k, v := range during {
		prev, had := before[k]
		if now, ok := after[k]; !ok || now != v || had && v == prev {
			continue
		}
		if had {
			after[k] = prev
		} else {
			delete(after, k)
		}
	}
	if maps.Equal(before, after) {
		return old, nil
	}
	return after.encode(), nil
}
func (t Session) restore() error {
	var r record
	err := readJSON(t.pending, &r)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	old, err := os.ReadFile(t.backup)
	if err != nil {
		return err
	}
	if digest(old) != r.Backup {
		return errors.New("The settings backup has changed. Check the backup before restoring.")
	}
	if !r.Existed {
		old = nil
	}
	cur, err := readSettings(t.target)
	if err != nil {
		return err
	}
	out, err := merge(old, []byte(r.Applied), cur)
	if err != nil {
		return err
	}
	if !same(out, cur) {
		if check, e := readSettings(t.target); e != nil || !same(cur, check) {
			return errors.New("Settings changed. Close the game and check again.")
		}
		if out == nil {
			err = os.Remove(t.target)
		} else {
			err = atomicFile(t.target, out)
		}
		if err != nil {
			return err
		}
	}
	return os.Remove(t.pending)
}
func bit(b bool) int {
	if b {
		return 1
	}
	return 0
}
func requested(p Profile, prev Settings) (Settings, bool) {
	m := maps.Clone(prev)
	for k := range schema.Options {
		if p[k] != nil {
			m[k] = p.n(k)
		}
	}
	for k, ctrl := range map[string]string{"motion_blur": "weight", "film_grain": "grain", "lens_reflections": "lens", "bloom": "bloom"} {
		m[k] = bit(p.on(ctrl))
	}
	hd := p.on("optics") && p.n("order") == 2 && m["post_resolution"] == 0
	if p.on("optics") {
		m["depth_of_field"] = 1
	}
	if hd {
		m["post_resolution"] = 720
	}
	return m, hd
}
func (t Session) prepare(old []byte, prev, next Settings) error {
	if maps.Equal(prev, next) {
		return nil
	}
	if _, err := os.Stat(t.pending); !os.IsNotExist(err) {
		return errors.New("Restore the pending session first.")
	}
	if err := atomicFile(t.backup, old); err != nil {
		return err
	}
	b := next.encode()
	if err := writeJSON(t.pending, record{old != nil, digest(old), string(b)}); err != nil {
		return err
	}
	if check, e := readSettings(t.target); e != nil || !same(old, check) {
		os.Remove(t.pending)
		return errors.New("Settings changed during startup. Please try again.")
	}
	return atomicFile(t.target, b)
}
