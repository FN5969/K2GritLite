package main

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestOfflineGate(t *testing.T) {
	t.Setenv("KZ_NET", "")
	dir := t.TempDir()
	must(t, offlineCheck(dir))
	p := filepath.Join(dir, "k2xpc.cfg")
	data := []byte("data_folder C:\\Games\\K2XPC\r\nonline_server list\r\nonline 0\r\n")
	must(t, os.WriteFile(p, data, 0600))
	must(t, offlineCheck(dir))
	online := append(bytes.Clone(data), []byte("online 1\r\n")...)
	must(t, os.WriteFile(p, online, 0600))
	if e := offlineCheck(dir); e == nil || !strings.Contains(e.Error(), "offline") {
		t.Fatal(e)
	}
	got, e := os.ReadFile(p)
	must(t, e)
	if !bytes.Equal(got, online) {
		t.Fatal("modified launcher preferences")
	}
	must(t, os.Remove(p))
	t.Setenv("KZ_NET", "C:\\Game\\online.cfg")
	if offlineCheck(dir) == nil {
		t.Fatal("inherited online config accepted")
	}
}
func TestV4ForwardingOnly(t *testing.T) {
	s := work(t)
	s.ver = "1.3.2"
	s.work = defaults()
	s.work.Current = Profile{}
	s.work.FxOnly = true
	env, e := s.prepare(session(s.dir, s.game))
	must(t, e)
	defer s.cleanup()
	if s.camera != nil {
		t.Fatal("camera not requested")
	}
	if !slices.Contains(env, "KZ_GAME_MODULE="+filepath.Join(s.runDir, "k2xpc_game.dll")) {
		t.Fatal("missing offline guard")
	}
	if slices.ContainsFunc(env, func(v string) bool { return strings.HasPrefix(v, "K2G_CAMERA=") }) {
		t.Fatal("camera shared state not requested")
	}
}
func TestModuleExportCheck(t *testing.T) {
	dir := t.TempDir()
	p := filepath.Join(dir, "module.dll")
	b, e := files.ReadFile("payload/K2GritCamera.dll")
	must(t, e)
	must(t, os.WriteFile(p, b, 0600))
	must(t, verifyModule(p, true))
	must(t, verifyModule(p, false))
	must(t, os.WriteFile(p, []byte("not a module"), 0600))
	if verifyModule(p, true) == nil {
		t.Fatal("invalid DLL accepted")
	}
}
func TestV17ProfileReadOnlyMigration(t *testing.T) {
	s := work(t)
	b := s.book
	b.Height = 8
	b.Current["ads_radius"] = float64(173)
	b.Undo = []State{defaults()}
	p := filepath.Join(s.dir, "profile17.json")
	must(t, writeJSON(p, b))
	old, e := os.ReadFile(p)
	must(t, e)
	got, e := loadBook(s.dir)
	must(t, e)
	if got.Height != 8 || got.Current.n("ads_radius") != 173 || len(got.Undo) != 1 {
		t.Fatal("lost 1.7 profile/history")
	}
	must(t, s.store(got))
	after, e := os.ReadFile(p)
	must(t, e)
	if !bytes.Equal(old, after) {
		t.Fatal("old profile modified")
	}
	if _, e = os.Stat(filepath.Join(s.dir, "profile18.json")); e != nil {
		t.Fatal(e)
	}
}
func TestNewSettingsPreserved(t *testing.T) {
	p := defaults().Current
	old := Settings{"shadows": 4097, "shadow_distance": 175, "character_detail": 225, "shadow_steady": 1, "head_bob": 0, "vibration_strength": 65, "aim_reload": 1}
	next, _ := requested(p, old)
	for k, v := range old {
		if next[k] != v {
			t.Fatalf("new setting %s changed", k)
		}
	}
}
