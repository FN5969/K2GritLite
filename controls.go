package main

import (
	"errors"
	"slices"
	"sync/atomic"
)

type Block struct {
	name  string
	words *[8]uint32
	close func()
}

func (b *Block) put(i, n int)     { atomic.StoreUint32(&b.words[i], uint32(n)) }
func (b *Block) get(i int) uint32 { return atomic.LoadUint32(&b.words[i]) }
func (b *Block) camera() any {
	if b == nil {
		return nil
	}
	return map[string]uint32{"mode": b.get(3), "mm": b.get(4), "tick": b.get(5), "view": b.get(6), "events": b.get(7)}
}

// ABI shared with native/layer.c and native/camera.cpp. Write flag words last.
func (s *Studio) syncControls(preview int) {
	if s.camera != nil {
		s.camera.put(2, bit(s.work.Guard))
		s.camera.put(1, s.work.Height)
	}
	b := s.focus
	if b == nil {
		return
	}
	p := s.work.Current
	n := p.n
	flags := n("optics") | n("order")<<8 | n("smooth")<<10 | n("flip")<<11
	for i, k := range schema.Actions {
		flags |= n(k) << (i + 1)
	}
	b.put(1, 100<<8)
	b.put(3, n("ads_radius")|n("near_gain")<<9|n("ads_mix")<<18)
	b.put(4, n("background")|n("peripheral")<<8|n("shock")<<16|n("cutoff")<<24)
	b.put(5, n("enter")|n("leave")<<10|n("duration")<<20)
	b.put(6, n("aim_time")|n("zoom")<<10|n("swap_time")<<18)
	if !p.on("optics") {
		flags = 0
	}
	b.put(2, flags)
	if preview != 0 || flags == 0 {
		counter := (int(b.get(7)) >> 8) + 1
		b.put(7, counter<<8|preview)
	}
}

type Request struct {
	P                          Profile `json:"p"`
	Height                     *int
	Guard, FxOnly              *bool
	Name, Consent, Address, Op string
	Enabled                    bool
	Session, Preview           int
	Revision                   *int
	Changes                    Profile
}

func (s *Studio) live(a Request, pc bool) error {
	if !s.running || s.focus == nil || !s.online || s.session != a.Session {
		return errors.New("Start a Lite session and wait for the shaders.")
	}
	if a.Op == "restore" {
		s.work = s.book.State.clone()
		s.syncControls(7)
		s.revision++
		return nil
	}
	if a.Op == "keep" && pc {
		return s.commit(s.work.clone())
	}
	invalid := errors.New("Invalid live control.")
	if a.Op != "change" || a.Preview < 0 || a.Preview > 7 {
		return invalid
	}
	n := s.work.clone()
	for k, v := range a.Changes {
		if (k == "height" || k == "guard") && s.camera == nil {
			return errors.New("Launch with camera lift or automatic optics first.")
		}
		switch k {
		case "height":
			i, ok := asInt(v)
			if !ok {
				return invalid
			}
			n.Height = i
		case "guard":
			b, ok := v.(bool)
			if !ok {
				return invalid
			}
			n.Guard = b
		default:
			if !slices.Contains(schema.Optics, k) {
				return invalid
			}
			n.Current[k] = v
		}
	}
	if e := n.validate(false); e != nil {
		return e
	}
	s.work = n
	s.syncControls(a.Preview)
	s.revision++
	return nil
}
func (s *Studio) save(a Request, del bool) error {
	if a.Revision == nil || s.revision != *a.Revision {
		return errors.New("Settings changed. Reload the panel.")
	}
	n := s.book.State.clone()
	if !del {
		if a.Height == nil || a.Guard == nil || a.FxOnly == nil {
			return errors.New("Incomplete settings.")
		}
		n.Current = a.P
		n.Height = *a.Height
		n.Guard = *a.Guard
		n.FxOnly = *a.FxOnly
	}
	if a.Name != "" || del {
		if !validName(a.Name) {
			return errors.New("Choose a profile name of up to 32 characters.")
		}
		if del {
			delete(n.Saved, a.Name)
		} else {
			n.Saved[a.Name] = n.Current
		}
	}
	return s.commit(n)
}
