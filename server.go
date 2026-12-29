package main

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	qrcode "github.com/skip2/go-qrcode"
	"io"
	"net"
	"net/http"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

type Phone struct {
	srv    *http.Server
	url    string
	qr     []byte
	paired bool
	last   time.Time
}

func addresses() []string {
	a := []string{}
	all, _ := net.InterfaceAddrs()
	for _, addr := range all {
		ip, _, e := net.ParseCIDR(addr.String())
		if e == nil && ip.To4() != nil && ip.IsPrivate() && !slices.Contains(a, ip.String()) {
			a = append(a, ip.String())
		}
	}
	slices.Sort(a)
	return a
}
func server(h http.HandlerFunc) *http.Server {
	return &http.Server{Handler: h, ReadTimeout: 6 * time.Second, ReadHeaderTimeout: 4 * time.Second, IdleTimeout: 15 * time.Second, MaxHeaderBytes: 8192}
}
func (s *Studio) enablePhone(address string) error {
	if !slices.Contains(addresses(), address) {
		return errors.New("Choose a private IPv4 address on this computer.")
	}
	ln, e := net.Listen("tcp4", address+":0")
	if e != nil {
		return e
	}
	host, key := ln.Addr().String(), token()
	p := &Phone{url: "http://" + host + "/#" + key, last: time.Now()}
	p.qr, e = qrcode.Encode(p.url, qrcode.Medium, 360)
	if e != nil {
		ln.Close()
		return e
	}
	p.srv = server(s.handler(host, "/", key, p))
	s.stopPhone()
	s.phone = p
	go p.srv.Serve(ln)
	return nil
}
func (s *Studio) stopPhone() {
	if s.phone != nil {
		srv := s.phone.srv
		s.phone = nil
		go srv.Close()
	}
}
func headers(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Cache-Control", "no-store")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; object-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'none'")
}
func send(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, code int, why string) {
	send(w, code, map[string]string{"error": why})
}
func asset(w http.ResponseWriter, path string, mobile bool) bool {
	allowed := " notices.txt index.html ui.js scene.js style.css controls.js logo.svg "
	if mobile {
		allowed = " phone.html phone.js phone.css controls.js logo.svg "
	}
	if path == "" {
		path = "index.html"
		if mobile {
			path = "phone.html"
		}
	}
	if strings.ContainsAny(path, " /\\") || !strings.Contains(allowed, " "+path+" ") {
		return false
	}
	b, e := files.ReadFile("web/" + path)
	if e != nil {
		return false
	}
	typ := map[string]string{".txt": "text/plain", ".js": "text/javascript", ".html": "text/html", ".css": "text/css", ".svg": "image/svg+xml"}[filepath.Ext(path)]
	w.Header().Set("Content-Type", typ+"; charset=utf-8")
	w.Write(b)
	return true
}
func (s *Studio) handler(host, prefix, key string, phone *Phone) http.HandlerFunc {
	mobile := phone != nil
	return func(w http.ResponseWriter, r *http.Request) {
		headers(w)
		ip, _, _ := net.SplitHostPort(r.RemoteAddr)
		addr := net.ParseIP(ip)
		if r.Host != host || !strings.HasPrefix(r.URL.Path, prefix) || mobile && !addr.IsPrivate() || !mobile && !addr.IsLoopback() {
			fail(w, 403, "Access denied.")
			return
		}
		path := strings.TrimPrefix(r.URL.Path, prefix)
		if r.Method == "GET" && asset(w, path, mobile) {
			return
		}
		var a Request
		switch r.Method {
		case "GET":
			if mobile || !slices.Contains([]string{"state", "init", "pair.png"}, path) {
				fail(w, 404, "Unavailable.")
				return
			}
		case "POST":
			if r.Header.Get("Origin") != "http://"+host || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json") ||
				mobile && (path != "state" && path != "live" || subtle.ConstantTimeCompare([]byte(key), []byte(r.Header.Get("X-Grit-Key"))) != 1) ||
				!mobile && r.Header.Get("X-Studio") != "1" {
				fail(w, 403, "Access denied.")
				return
			}
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 16384))
			d.DisallowUnknownFields()
			if d.Decode(&a) != nil || d.Decode(new(any)) != io.EOF {
				fail(w, 400, "Invalid request.")
				return
			}
		default:
			fail(w, 405, "Method not allowed.")
			return
		}
		s.mu.Lock()
		var err error
		if mobile {
			if s.phone != phone {
				s.mu.Unlock()
				fail(w, 403, "Link expired.")
				return
			}
			phone.last = time.Now()
			phone.paired = true
			if path == "live" {
				err = s.live(a, false)
			}
		} else {
			if path == "pair.png" && r.Method == "GET" {
				p := s.phone
				s.mu.Unlock()
				if p == nil {
					fail(w, 404, "Phone access is off.")
					return
				}
				w.Header().Set("Content-Type", "image/png")
				w.Write(p.qr)
				return
			}
			if r.Method == "POST" {
				err = s.action(path, a)
				if err != nil {
					s.status("error", err.Error())
				}
			}
			s.last = time.Now()
		}
		// Serialize under the lock. A slow client must not delay cleanup.
		if err != nil {
			s.mu.Unlock()
			fail(w, 400, err.Error())
			return
		}
		data, e := json.Marshal(s.state(mobile, path))
		s.mu.Unlock()
		if e != nil {
			fail(w, 500, "Could not read settings.")
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.Write(data)
	}
}
