package main

import (
	"crypto/sha256"
	"debug/pe"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

const layerName = "VK_LAYER_K2Grit_native"

var known = map[string]string{
	"20907a681be662c325c39458880493a184bc725c0c4103e475ea048f0f07a04f": "1.1.0",
	"687147d38f4288238fb4464ed3b69045c02ca7c9ab7e1c129f872f7a5e796c4d": "1.1.2",
	"f24cdf62c84fbc3827714d89ab7eeebd86d2aa0cad51db55688e657ff0737508": "1.1.3",
	"1e62308979699cadb56e73f11695167fb2f7d279d48cd50bf8129e58a5caff79": "1.3.0",
	"f988cc7418d2dc3e31e62529c181e43bc33722a458eff3ef77f39cf581e86f59": "1.3.1",
	"a4bba02aa92494262244e250d40b4531f79ad9a002aab0a9a877b08abe01d375": "1.3.2",
}

func win64(path string) bool {
	f, err := pe.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	return f.Machine == pe.IMAGE_FILE_MACHINE_AMD64
}
func version(game string) (string, error) {
	exe := filepath.Join(game, "K2XPC.exe")
	if game == "" || !win64(exe) {
		return "", errors.New("Choose K2XPC.exe from the extracted Windows x64 release.")
	}
	f, e := os.Open(exe)
	if e != nil {
		return "", e
	}
	defer f.Close()
	h := sha256.New()
	if _, e = io.Copy(h, f); e != nil {
		return "", e
	}
	v := known[fmt.Sprintf("%x", h.Sum(nil))]
	if v == "" {
		return "Unknown", errors.New("Select the original Windows x64 K2XPC.exe from 1.1.0, 1.1.2, 1.1.3, 1.3.0, 1.3.1 or 1.3.2.")
	}
	if !win64(sourceModule(game)) {
		return v, errors.New("Start K2XPC once to finish setting up the game. Then choose Check again.")
	}
	if link4(v) {
		if e := verifyModule(sourceModule(game), true); e != nil {
			return v, errors.New("The game module is from an older or incomplete build. Open K2XPC, press BUILD GAME CODE, finish setup, then Check again.")
		}
		if e := offlineCheck(game); e != nil {
			return v, e
		}
	}
	return v, nil
}
func sourceModule(game string) string { return filepath.Join(game, "game", "k2xpc_game.dll") }
func extract(base string, camera bool) (string, error) {
	dir, e := os.MkdirTemp(base, "run-")
	if e != nil {
		return "", e
	}
	if strings.Contains(dir, ";") {
		os.Remove(dir)
		return "", errors.New("The local application folder must not contain semicolons.")
	}
	names := []string{"K2Grit.json", "K2GritLayer.dll"}
	if camera {
		names = append(names, "K2GritCamera.dll")
	}
	for _, file := range names {
		b, err := files.ReadFile("payload/" + file)
		if file == "K2GritCamera.dll" {
			file = "k2xpc_game.dll"
		}
		if err == nil {
			err = os.WriteFile(filepath.Join(dir, file), b, 0600)
		}
		if err != nil {
			os.RemoveAll(dir)
			return "", err
		}
	}
	return dir, nil
}

// Build a child-only environment. Never change OS Vulkan registration.
func environment(dir string, fallback bool) []string {
	var env []string
	path := "VK_ADD_LAYER_PATH"
	if fallback || os.Getenv("VK_LAYER_PATH") != "" {
		path = "VK_LAYER_PATH"
	}
	for _, kv := range os.Environ() {
		k, _, _ := strings.Cut(kv, "=")
		k = strings.ToUpper(k)
		if strings.HasPrefix(k, "K2G_") || k == "KZ_GAME_MODULE" || k == "KZ_SDK_ROOT" {
			continue
		}
		if dir != "" && (k == path || slices.Contains([]string{"VK_INSTANCE_LAYERS", "KZ_NO_UPDATE", "KZ_FPS", "KZ_POST_CHECK", "KZ_POST_HD", "KZ_SET_LIVE", "KZ_SATURATION", "KZ_GAMMA"}, k)) {
			continue
		}
		env = append(env, kv)
	}
	if dir != "" {
		for k, v := range map[string]string{path: dir, "VK_INSTANCE_LAYERS": layerName} {
			val := []string{v}
			for _, extra := range strings.Split(os.Getenv(k), ";") {
				if extra != "" && extra != v {
					val = append(val, extra)
				}
			}
			env = append(env, k+"="+strings.Join(val, ";"))
		}
		env = append(env, "KZ_NO_UPDATE=1")
	}
	return env
}
func (s *Studio) refresh() error {
	s.ready = false
	s.issue = ""
	s.layer = ""
	s.ver = ""
	if err := gameClosed(); err != nil {
		return err
	}
	if s.game != "" {
		if err := session(s.dir, s.game).restore(); err != nil {
			return err
		}
	}
	v, err := version(s.game)
	s.ver = v
	if err != nil {
		s.issue = err.Error()
		s.status("need", s.issue)
		return nil
	}
	dir, err := extract(s.dir, false)
	if err == nil {
		defer os.RemoveAll(dir)
		s.fallback, err = probe(dir)
	}
	if err != nil {
		s.layer = err.Error()
		s.status("need", s.layer)
		return nil
	}
	s.ready = true
	s.status("ok", "Ready. Choose a preset or press Play.")
	return nil
}
func (s *Studio) prepare(t Session) ([]string, error) {
	p := s.work.Current
	useCam := s.work.Height > 0 || p.dynamic()
	// ABI 4 always loads the forwarding adapter for the offline guard.
	// The four optional camera callbacks remain pure forwarding when off.
	useAdapter := useCam || link4(s.ver)
	var err error
	s.runDir, err = extract(s.dir, useAdapter)
	if err != nil {
		return nil, err
	}
	env := environment(s.runDir, s.fallback)
	events := filepath.Join(s.runDir, "layer.log")
	if err = os.WriteFile(events, nil, 0600); err != nil {
		return nil, err
	}
	s.focus, err = newBlock("Optics", 0x47464401)
	if err != nil {
		return nil, err
	}
	if useCam {
		s.camera, err = newBlock("Camera", 0x47430102)
		if err != nil {
			return nil, err
		}
		env = append(env, "K2G_CAMERA="+s.camera.name)
	}
	if useAdapter {
		env = append(env, "KZ_GAME_MODULE="+filepath.Join(s.runDir, "k2xpc_game.dll"), "K2G_SOURCE="+sourceModule(s.game))
	}
	s.syncControls(0)
	env = append(env, "K2G_STATUS="+events, "K2G_FOCUS="+s.focus.name, "K2G_DOF_MIX=100", "K2G_DOF_AIM=0", "K2G_DOF_EDGE=0")
	for k := range schema.Controls {
		n := p.n(k)
		if !s.work.FxOnly && !p.on("bloom") {
			if k == "bloom" {
				n = 100
			}
			if k == "dust" {
				n = 0
			}
		}
		env = append(env, "K2G_"+strings.ToUpper(k)+"="+strconv.Itoa(n))
	}
	old, err := readSettings(t.target)
	var prev Settings
	if err == nil {
		prev, err = parse(old)
	}
	if err != nil && !s.work.FxOnly {
		return nil, err
	}
	s.screen = p.on("film_amount") || p.on("optics") && p.on("breath")
	if s.screen {
		sat, ok := prev["saturation"]
		if !ok {
			sat = 100
		}
		if !s.work.FxOnly && p["saturation"] != nil {
			sat = p.n("saturation")
		}
		if sat == 100 || !slices.Contains(schema.Options["saturation"], sat) {
			sat = 101
		}
		env = append(env, "KZ_SATURATION="+strconv.Itoa(sat))
	}
	if !s.work.FxOnly {
		next, hd := requested(p, prev)
		s.hd = hd
		s.dof = p.on("optics") && p.n("depth_of_field") != 1
		if err := t.prepare(old, prev, next); err != nil {
			return nil, err
		}
	}
	return env, nil
}
func (s *Studio) cleanup() error {
	if s.camera != nil {
		s.camera.close()
		s.camera = nil
	}
	if s.focus != nil {
		s.focus.close()
		s.focus = nil
	}
	if s.runDir != "" {
		if err := os.RemoveAll(s.runDir); err != nil {
			s.log("A temporary folder is still in use. " + s.runDir)
		}
		s.runDir = ""
	}
	s.online = false
	s.dof = false
	s.hd = false
	s.screen = false
	s.running = false
	s.work = s.book.State.clone()
	s.revision++
	return session(s.dir, s.game).restore()
}
func (s *Studio) start(mod bool) error {
	if err := gameClosed(); err != nil {
		return err
	}
	if s.game == "" || !win64(filepath.Join(s.game, "K2XPC.exe")) {
		return errors.New("Choose K2XPC.exe first.")
	}
	t := session(s.dir, s.game)
	if err := t.restore(); err != nil {
		return err
	}
	s.active = ""
	s.failed = false
	env := environment("", false)
	var err error
	if mod {
		if !s.ready {
			return errors.New("Check the game first.")
		}
		if v, e := version(s.game); e != nil || v != s.ver {
			s.ready = false
			if e != nil {
				return e
			}
			return errors.New("The game has changed. Select Check again.")
		}
		env, err = s.prepare(t)
	}
	cmd := exec.Command(filepath.Join(s.game, "K2XPC.exe"), "--play")
	cmd.Dir = s.game
	cmd.Env = env
	if err == nil {
		err = cmd.Start()
	}
	if err != nil {
		return errors.Join(err, s.cleanup())
	}
	s.session++
	s.running = true
	if mod {
		s.status("idle", "Game started. Waiting for Vulkan…")
	} else {
		s.status("ok", "Original game started.")
	}
	go s.monitor(cmd, mod)
	return nil
}
func (s *Studio) events() {
	data, err := os.ReadFile(filepath.Join(s.runDir, "layer.log"))
	if err != nil {
		return
	}
	words := strings.Fields(string(data))
	has := func(k string) bool { return slices.Contains(words, k) }
	s.online = s.online || has("focus")
	s.failed = s.failed || has("fallback") || has("invalid")
	if s.failed {
		if s.phase != "error" {
			s.status("error", "A shader failed to load. Using the game effect.")
		}
		return
	}
	if !has("hd") && !has("standard") && !has("film") && !has("hdr") {
		return
	}
	names := []string{}
	for _, pair := range [][2]string{{"standard", "Original"}, {"hd", "HD"}, {"film", "grain"}, {"hdr", "HDR"}, {"clock", "FPS"}, {"focus", "optics"}} {
		if has(pair[0]) {
			names = append(names, pair[1])
		}
	}
	a := strings.Join(names, " + ")
	if a != s.active {
		s.active = a
		s.status("ok", "Grit shaders connected · "+a)
	}
}
func (s *Studio) monitor(cmd *exec.Cmd, mod bool) {
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	tick := time.NewTicker(400 * time.Millisecond)
	defer tick.Stop()
	for {
		select {
		case <-tick.C:
			if mod {
				s.mu.Lock()
				s.events()
				s.mu.Unlock()
			}
		case err := <-done:
			s.mu.Lock()
			defer s.mu.Unlock()
			if mod {
				s.events()
			}
			s.stopPhone()
			restore := s.cleanup()
			switch {
			case restore != nil:
				s.ready = false
				s.status("error", "Backup retained. Select Check again. "+restore.Error())
			case err != nil:
				s.status("error", "Game exited with an error ("+err.Error()+"). See userdata\\k2xpc.log.")
			case mod && (s.active == "" || s.failed):
				s.status("need", "Game closed. Shader loading was not confirmed.")
			default:
				s.status("ok", "Game closed. Temporary changes reverted.")
			}
			return
		}
	}
}
