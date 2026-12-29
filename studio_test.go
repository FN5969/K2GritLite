package main

import (
	"bytes"
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"
)

func must(t *testing.T, e error) {
	t.Helper()
	if e != nil {
		t.Fatal(e)
	}
}
func work(t *testing.T) *Studio {
	t.Helper()
	dir := t.TempDir()
	b := Book{State: defaults()}
	return &Studio{game: filepath.Join(dir, "Game"), dir: dir, book: b, work: b.State.clone(), logs: []string{}}
}
func TestPresets(t *testing.T) {
	for name, p := range schema.Presets {
		if err := p.validate(false); err != nil {
			t.Fatal(name, err)
		}
	}
	for k, lim := range schema.Controls {
		p := maps.Clone(schema.Presets["base"])
		p[k] = float64(lim[2] + 1)
		if p.validate(false) == nil {
			t.Fatal(k)
		}
	}
	p := maps.Clone(schema.Presets["base"])
	p["msaa"] = float64(3)
	if p.validate(false) == nil {
		t.Fatal("invalid MSAA accepted")
	}
}
func TestMigrateAndHistory(t *testing.T) {
	s := work(t)
	x := defaults()
	x.Height = 9
	x.Current["ads_radius"] = float64(182)
	x.Current["dof_edge"] = float64(30)
	x.Saved["Custom"] = maps.Clone(x.Current)
	path := filepath.Join(s.dir, "profile16.json")
	must(t, writeJSON(path, x))
	old, e := os.ReadFile(path)
	must(t, e)
	b, e := loadBook(s.dir)
	must(t, e)
	if b.Height != 9 || b.Current.n("ads_radius") != 182 || len(b.Saved) != 1 {
		t.Fatal("lost 1.6 settings")
	}
	if _, found := b.Current["dof_edge"]; found {
		t.Fatal("retired key imported")
	}
	s.book = b
	must(t, s.commit(defaults()))
	must(t, s.history(false))
	if !reflect.DeepEqual(s.work, b.State) {
		t.Fatal("undo")
	}
	must(t, s.history(true))
	if !reflect.DeepEqual(s.work, defaults()) {
		t.Fatal("redo")
	}
	for i := 0; i < 30; i++ {
		n := s.work.clone()
		n.Height = i % 16
		must(t, s.commit(n))
	}
	got, e := loadBook(s.dir)
	must(t, e)
	if len(got.Undo) != 20 || got.Height != 13 {
		t.Fatal("history limit")
	}
	after, e := os.ReadFile(path)
	must(t, e)
	if !bytes.Equal(old, after) {
		t.Fatal("old profile modified")
	}
}
func TestRestore(t *testing.T) {
	for idx, old := range [][]byte{nil, {}, []byte("\xef\xbb\xbfmsaa 4\npost_resolution 0\r\n  motion_blur 0\n")} {
		t.Run([]string{"missing", "empty", "BOM"}[idx], func(t *testing.T) {
			s := work(t)
			a := session(s.dir, s.game)
			if old != nil {
				must(t, atomicFile(a.target, old))
			}
			prev, e := parse(old)
			must(t, e)
			p := s.work.Current
			p["optics"] = float64(1)
			p["order"] = float64(2)
			next, hd := requested(p, prev)
			if !hd || next["post_resolution"] != 720 || next["depth_of_field"] != 1 {
				t.Fatal("combined")
			}
			must(t, a.prepare(old, prev, next))
			must(t, session(s.dir, s.game).restore())
			must(t, a.restore())
			after, e := readSettings(a.target)
			must(t, e)
			if !same(old, after) {
				t.Fatalf("restore %q -> %q", old, after)
			}
		})
	}
}
func TestMergeAndRecovery(t *testing.T) {
	old := []byte("msaa 4\nfps 90\nvolume 11\n")
	applied := []byte("msaa 1\nfps 120\nvolume 11\nbloom 1\n")
	current := []byte("msaa 1\nfps 60\nvolume 12\nbloom 1\nnew_key 1\n")
	after, e := merge(old, applied, current)
	must(t, e)
	v, e := parse(after)
	must(t, e)
	if !maps.Equal(v, Settings{"msaa": 4, "fps": 60, "volume": 12, "new_key": 1}) {
		t.Fatal(v)
	}
	s := work(t)
	a := session(s.dir, s.game)
	must(t, atomicFile(a.target, old))
	prev, e := parse(old)
	must(t, e)
	next, _ := requested(s.work.Current, prev)
	must(t, a.prepare(old, prev, next))
	must(t, atomicFile(a.backup, []byte("invalid")))
	if a.restore() == nil {
		t.Fatal("modified backup accepted")
	}
	if _, e := os.Stat(a.pending); e != nil {
		t.Fatal("lost recovery journal")
	}
}
func TestChildSettingsAndLiveControl(t *testing.T) {
	s := work(t)
	s.book.Height = 7
	p := s.book.Current
	p["optics"] = float64(1)
	p["ads"] = float64(1)
	p["order"] = float64(2)
	s.work = s.book.State.clone()
	a := session(s.dir, s.game)
	env, e := s.prepare(a)
	must(t, e)
	defer s.cleanup()
	for _, v := range []string{"K2G_DOF_MIX=100", "K2G_DOF_EDGE=0", "KZ_SATURATION=101", "K2G_SOURCE=" + sourceModule(s.game), "KZ_GAME_MODULE=" + filepath.Join(s.runDir, "k2xpc_game.dll")} {
		if !slices.Contains(env, v) {
			t.Fatal(v)
		}
	}
	if !s.hd || s.camera.get(1) != 7 || s.focus.get(2)&3 != 3 {
		t.Fatal("initial values")
	}
	s.online = true
	s.running = true
	s.session = 1
	r := Request{Op: "change", Session: 1, Preview: 3, Changes: Profile{"height": float64(10), "ads_radius": float64(206)}}
	must(t, s.live(r, false))
	if s.camera.get(1) != 10 || s.focus.get(3)&511 != 206 || s.focus.get(7) != 259 {
		t.Fatal("shared controls")
	}
	r.Op = "keep"
	if s.live(r, false) == nil {
		t.Fatal("remote save")
	}
	r.Op = "restore"
	must(t, s.live(r, false))
	if s.work.Height != 7 || s.focus.get(7)&255 != 7 {
		t.Fatal("restore")
	}
	r.Op = "change"
	must(t, s.live(r, false))
	r.Op = "keep"
	must(t, s.live(r, true))
	if s.book.Height != 10 {
		t.Fatal("keep")
	}
	r.Op = "change"
	for _, bad := range []Profile{{"height": float64(16)}, {"weight": float64(3)}, {"ads_radius": float64(0.1)}, {"guard": "false"}} {
		r.Changes = bad
		if s.live(r, false) == nil {
			t.Fatal(bad)
		}
	}
	dir := s.runDir
	must(t, s.cleanup())
	if _, err := os.Stat(dir); !os.IsNotExist(err) {
		t.Fatal("runtime was not cleaned up")
	}
	if _, err := os.Stat(a.target); !os.IsNotExist(err) {
		t.Fatal("settings were not removed")
	}
}
func TestShaderOnly(t *testing.T) {
	s := work(t)
	s.work.FxOnly = true
	a := session(s.dir, s.game)
	old := []byte("custom format")
	must(t, atomicFile(a.target, old))
	env, e := s.prepare(a)
	must(t, e)
	if s.camera != nil {
		t.Fatal("unneeded camera")
	}
	for _, v := range env {
		if strings.HasPrefix(v, "KZ_GAME_MODULE=") {
			t.Fatal("module enabled")
		}
	}
	must(t, s.cleanup())
	after, e := os.ReadFile(a.target)
	must(t, e)
	if !bytes.Equal(old, after) {
		t.Fatal("changed file")
	}
}
func TestPhoneIsolation(t *testing.T) {
	s := work(t)
	ph := &Phone{last: time.Now()}
	s.phone = ph
	host := "192.168.10.1:7777"
	h := s.handler(host, "/", "test", ph)
	call := func(path, key, ip, origin string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(http.MethodPost, "http://"+host+"/"+path, strings.NewReader("{}"))
		req.RemoteAddr = ip + ":1234"
		req.Header.Set("X-Grit-Key", key)
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h(w, req)
		return w
	}
	origin := "http://" + host
	ip := "192.168.10.2"
	ok := call("state", "test", ip, origin)
	if ok.Code != 200 {
		t.Fatal(ok.Code)
	}
	var response map[string]any
	must(t, json.Unmarshal(ok.Body.Bytes(), &response))
	for _, k := range []string{"game", "logs", "saved", "addresses", "phone"} {
		if _, found := response[k]; found {
			t.Fatal(k)
		}
	}
	for _, k := range []string{"choose", "reset", "save", "log", "play", "quick", "pair.png", "init"} {
		if call(k, "test", ip, origin).Code != 403 {
			t.Fatal(k)
		}
	}
	if call("state", "old", ip, origin).Code != 403 || call("state", "test", ip, "http://example.org").Code != 403 || call("state", "test", "203.0.113.1", origin).Code != 403 {
		t.Fatal("authorization")
	}
	s.phone = nil
	if call("state", "test", ip, origin).Code != 403 {
		t.Fatal("revocation")
	}
}
