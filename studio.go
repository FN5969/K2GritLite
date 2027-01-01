package main

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"sync"
	"time"
)

type Studio struct {
	mu                                                        sync.Mutex
	dir, game, runDir, ver, issue, layer, phase, note, active string
	ready, fallback, failed, running, online, screen, hd, dof bool
	session, revision                                         int
	book                                                      Book
	work                                                      State
	focus, camera                                             *Block
	phone                                                     *Phone
	logs                                                      []string
	last                                                      time.Time
}

func (s *Studio) log(v string) {
	line := time.Now().Format("15:04:05  ") + v
	s.logs = append(s.logs, line)
	if len(s.logs) > 36 {
		s.logs = s.logs[len(s.logs)-36:]
	}
	f, err := os.OpenFile(filepath.Join(s.dir, "studio18.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0600)
	if err == nil {
		f.WriteString(line + "\r\n")
		f.Close()
	}
}
func (s *Studio) status(phase, note string) { s.phase = phase; s.note = note; s.log(note) }
func (s *Studio) state(phone bool, action string) map[string]any {
	v := map[string]any{"p": s.work.Current, "height": s.work.Height, "guard": s.work.Guard, "fxonly": s.work.FxOnly,
		"session": s.session, "revision": s.revision, "running": s.running, "online": s.online, "live": s.camera.camera(),
		"changed": !reflect.DeepEqual(s.book.State, s.work), "temp_hd": s.hd, "temp_dof": s.dof, "screen_ready": s.screen}
	if phone {
		return v
	}
	var url string
	var connected bool
	if s.phone != nil {
		url = s.phone.url
		connected = s.phone.paired && time.Since(s.phone.last) < 6*time.Second
	}
	v["phone"] = map[string]any{"connected": connected, "url": url}
	v["game"] = s.game
	v["ver"] = s.ver
	v["layer"] = s.layer
	v["ready"] = s.ready
	v["issue"] = s.issue
	v["can_undo"] = len(s.book.Undo) > 0
	v["can_redo"] = len(s.book.Redo) > 0
	v["saved"] = s.book.Saved
	v["busy"] = s.running
	v["phase"] = s.phase
	v["note"] = s.note
	v["active"] = s.active
	v["focus"] = s.focus != nil
	v["logs"] = s.logs
	if action == "init" {
		v["presets"] = schema.Presets
	}
	if action == "init" || action == "interfaces" {
		v["addresses"] = addresses()
	}
	return v
}
func (s *Studio) selectGame(game string) error {
	if game == "" {
		return nil
	}
	if !filepath.IsAbs(game) {
		return errors.New("Choose the folder containing K2XPC.exe.")
	}
	if e := gameClosed(); e != nil {
		return e
	}
	if s.game != "" {
		if e := session(s.dir, s.game).restore(); e != nil {
			return e
		}
	}
	if err := atomicFile(filepath.Join(s.dir, "game18.txt"), []byte(game)); err != nil {
		return err
	}
	s.game = game
	s.active = ""
	return s.refresh()
}
func (s *Studio) action(action string, r Request) error {
	switch action {
	case "interfaces":
		return nil
	case "phone":
		if r.Enabled {
			return s.enablePhone(r.Address)
		}
		s.stopPhone()
		return nil
	case "live":
		return s.live(r, true)
	case "log":
		return openFile(filepath.Join(s.dir, "studio18.log"))
	}
	if s.running {
		return errors.New("Please wait for the game to close.")
	}
	switch action {
	case "save", "delete", "play":
		if e := s.save(r, action == "delete"); e != nil {
			return e
		}
		if action == "play" {
			return s.start(true)
		}
		s.status("ok", "Profile saved.")
		return nil
	case "quick":
		return s.start(true)
	case "original":
		return s.start(false)
	case "undo", "redo":
		return s.history(action == "redo")
	case "choose":
		return s.selectGame(chooseGame())
	case "check":
		return s.refresh()
	case "reset":
		if r.Consent != "reset" {
			return errors.New("Confirm the reset first.")
		}
		if e := gameClosed(); e != nil {
			return e
		}
		if s.game != "" {
			if e := session(s.dir, s.game).restore(); e != nil {
				return e
			}
		}
		if e := s.commit(defaults()); e != nil {
			return e
		}
		s.stopPhone()
		s.status("ok", "Settings reset. Undo is available.")
		return nil
	}
	return errors.New("Unknown action.")
}
func newStudio(dir, game string) *Studio {
	log := filepath.Join(dir, "studio18.log")
	if f, e := os.Stat(log); e == nil && f.Size() > 512*1024 {
		os.Rename(log, log+".old")
	}
	b, err := loadBook(dir)
	s := &Studio{dir: dir, game: game, logs: []string{}, book: b, work: b.State.clone(), last: time.Now()}
	if err != nil {
		s.log("Could not import profile. " + err.Error())
		// Keep bad input for inspection instead of replacing it on first Save.
		p := filepath.Join(dir, "profile18.json")
		if data, e := os.ReadFile(p); e == nil {
			atomicFile(p+".invalid-"+token(), data)
		}
	}
	if err := s.refresh(); err != nil {
		s.status("error", err.Error())
	}
	return s
}
