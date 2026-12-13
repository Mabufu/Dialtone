package main

import (
	"encoding/binary"
	"errors"
	"fmt"
	"time"
)

type dock interface {
	write([]byte) error
	read() ([]byte, error)
	close()
}

func (m *model) command(op string, args ...byte) []byte {
	b := make([]byte, m.packet+1)
	b[0] = m.report
	copy(b[1:], "CRT\x00\x00"+op)
	copy(b[6+len(op):], args)
	return b
}

type display struct {
	bright int
	keys   []string
}

func (s *display) sync(d dock, c *Config) error {
	if c == nil {
		return nil
	}
	m := byName(c.Model)
	if len(s.keys) != len(m.codes) {
		s.keys = make([]string, len(m.codes))
	}
	if s.bright != c.Brightness {
		if err := d.write(m.command("LIG", 0, 0, byte(c.Brightness))); err != nil {
			return err
		}
		s.bright = c.Brightness
	}
	page := c.page(c.Active)
	for i := range s.keys {
		output := m.output(i)
		if output == nil {
			continue
		}
		jpg := page.Keys[i].JPEG
		if string(jpg) == s.keys[i] {
			continue
		}
		header := m.command("BAT")
		binary.BigEndian.PutUint32(header[9:13], uint32(len(jpg)))
		header[13] = byte(output.Slot)
		if err := d.write(header); err != nil {
			return err
		}
		for off := 0; off < len(jpg); off += m.packet {
			packet := make([]byte, m.packet+1)
			packet[0] = m.report
			copy(packet[1:], jpg[off:])
			if err := d.write(packet); err != nil {
				return err
			}
		}
		if err := d.write(m.command("STP")); err != nil {
			return err
		}
		s.keys[i] = string(jpg)
	}
	return nil
}

func (a *app) session(d dock, id string) error {
	defer d.close()
	m := byUSB(id)
	if m == nil {
		return errors.New("unknown dock")
	}
	target := a.editor(m.ID)
	if target == nil {
		return errors.New("model layout unavailable")
	}
	if err := d.write(m.command("DIS")); err != nil {
		return err
	}
	if err := d.write(m.command("CONNECT")); err != nil {
		return err
	}
	s := display{bright: -1}
	next := time.Now().Add(6 * time.Second)
	var last *Config
	var sawPress [256]bool
	for {
		select {
		case <-a.stop:
			return d.write(m.command("CLE", 0, 0, 'D', 'C'))
		default:
		}
		c := target.snapshot()
		if c != last {
			if c != nil && byName(c.Model) != m {
				return errors.New("wrong device layout")
			}
			if err := s.sync(d, c); err != nil {
				return err
			}
			last = c
		}
		a.connection(true, id, "")
		if time.Now().After(next) {
			if err := d.write(m.command("CONNECT")); err != nil {
				return err
			}
			next = time.Now().Add(6 * time.Second)
		}
		payload, err := d.read()
		if err != nil {
			return err
		}
		// Some older 293S firmware sends state 0 alone. Once a press is
		// observed on that key, always treat zero as a release.
		if m.ID == "293s" && len(payload) >= 11 {
			code := payload[9]
			if payload[10] == 1 {
				sawPress[code] = true
			} else if payload[10] == 0 && !sawPress[code] {
				payload[10] = 1
			}
		}
		if i := m.decode(payload); i >= 0 && c != nil {
			target.trigger(i, c)
		}
	}
}

var offline = errors.New("Plug in a supported MiraBox and fully exit Stream Dock, including its tray icon.")

func (a *app) watch() {
	defer close(a.done)
	for {
		d, id, err := openDock()
		if err == nil {
			err = a.session(d, id)
			err = fmt.Errorf("USB connection interrupted (%v). Reconnecting…", err)
		}
		a.connection(false, id, err.Error())
		select {
		case <-a.stop:
			return
		case <-time.After(2 * time.Second):
		}
	}
}
