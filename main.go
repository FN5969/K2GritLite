package main

import (
	"errors"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

func existing(path string, quick bool) error {
	for i := 0; i < 10; i++ {
		raw, _ := os.ReadFile(path)
		url := string(raw)
		if regexp.MustCompile(`^http://127\.0\.0\.1:[0-9]+/[a-zA-Z0-9_-]+/$`).MatchString(url) {
			if quick {
				req, _ := http.NewRequest("POST", url+"quick", strings.NewReader("{}"))
				req.Header.Set("Origin", "http://"+req.Host)
				req.Header.Set("Content-Type", "application/json")
				req.Header.Set("X-Studio", "1")
				client := http.Client{Timeout: 6 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
				if r, e := client.Do(req); e == nil {
					r.Body.Close()
					if r.StatusCode == 200 {
						return nil
					}
				}
			}
			return browser(url)
		}
		time.Sleep(250 * time.Millisecond)
	}
	return errors.New("K2 Grit is already running. Check the open window.")
}
func run() error {
	base, e := os.UserCacheDir()
	if e != nil {
		return e
	}
	dir := filepath.Join(base, "K2GritLite")
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	quick := len(os.Args) == 2 && os.Args[1] == "--play"
	pick := len(os.Args) == 2 && os.Args[1] == "--choose"
	sessionURL := filepath.Join(dir, "session.url")
	lock, e := os.OpenFile(filepath.Join(dir, "studio.lock"), os.O_CREATE|os.O_RDWR, 0600)
	if e != nil {
		return e
	}
	defer lock.Close()
	if e = lockFile(lock); e != nil {
		return existing(sessionURL, quick)
	}
	os.Remove(sessionURL)
	gamePath := filepath.Join(dir, "game18.txt")
	raw, _ := os.ReadFile(gamePath)
	game := string(raw)
	if !filepath.IsAbs(game) {
		raw, _ = os.ReadFile(filepath.Join(dir, "game17.txt"))
		game = string(raw)
		if !filepath.IsAbs(game) {
			game = previousGame(dir)
		}
	}
	if game == "" {
		exe, _ := os.Executable()
		if win64(filepath.Join(filepath.Dir(exe), "K2XPC.exe")) {
			game = filepath.Dir(exe)
		}
	}
	s := newStudio(dir, game)
	if pick {
		if e = s.selectGame(chooseGame()); e != nil {
			s.status("error", e.Error())
		}
	}
	if s.game != "" {
		if e = atomicFile(gamePath, []byte(s.game)); e != nil {
			return e
		}
	}
	ln, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		return e
	}
	defer ln.Close()
	host, prefix := ln.Addr().String(), "/"+token()+"/"
	url := "http://" + host + prefix
	srv := server(s.handler(host, prefix, "", nil))
	defer srv.Close()
	if e = atomicFile(sessionURL, []byte(url)); e != nil {
		return e
	}
	defer os.Remove(sessionURL)
	if quick {
		s.mu.Lock()
		if e = s.start(true); e != nil {
			quick = false
			s.status("error", e.Error())
		}
		s.mu.Unlock()
	}
	started := time.Now()
	go srv.Serve(ln)
	if !quick {
		if e = browser(url); e != nil {
			return e
		}
	}
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()
	for range ticker.C {
		s.mu.Lock()
		if s.phone != nil && time.Since(s.phone.last) > 30*time.Minute {
			s.stopPhone()
		}
		if quick && s.last.After(started) {
			quick = false
		}
		idle := !s.running && (quick || time.Since(s.last) > 100*time.Second)
		if idle {
			s.stopPhone()
		}
		warn := idle && quick && s.phase == "error"
		msg := s.note
		s.mu.Unlock()
		if idle {
			if warn {
				return errors.New(msg)
			}
			return nil
		}
	}
	return nil
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "--probe" {
		if !checkVulkan() {
			os.Exit(1)
		}
		return
	}
	if e := run(); e != nil {
		alert(e.Error())
	}
}
