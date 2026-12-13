package main

import (
	"slices"
	"strings"
)

// Controls are ordered as displays, extra buttons, then three slots per
// encoder (left, press, right). Screen slot IDs need not equal input IDs.
type screen struct{ Slot, Width, Height int }
type model struct {
	ID, Name          string
	Columns, Rotation int
	Screens           []screen
	DialScreen        *screen
	Buttons, Dials    []string
	USB               []string
	codes             []byte
	packet            int
	report            byte
}

// Some models have a separate display for the dial's push action.
func (m *model) output(i int) *screen {
	if i < len(m.Screens) {
		return &m.Screens[i]
	}
	if i == len(m.Screens)+len(m.Buttons)+1 {
		return m.DialScreen
	}
	return nil
}

func (m *model) dimensions(i int, legacy bool) (int, int) {
	if legacy && m.ID == "h1pro" {
		return 70, 70
	}
	if legacy && m.ID == "n3" {
		return 60, 60
	}
	s := m.output(i)
	return s.Width, s.Height
}
func (m *model) decode(b []byte) int {
	if len(b) < 11 || (string(b[:3]) == "ACK" && string(b[4:7]) == "ARX") {
		return -1
	}
	i := slices.Index(m.codes, b[9])
	if i < 0 {
		return -1
	}
	if m.ID == "n4" || m.ID == "n4pro" {
		if b[9] == 0x38 || b[9] == 0x39 {
			if b[10] == 0 {
				return i
			}
			return -1
		}
	}
	dial := i - len(m.Screens) - len(m.Buttons)
	if b[10] == 1 || dial >= 0 && dial%3 != 1 {
		return i
	}
	return -1
}

func makeModels() []*model {
	var list []*model
	add := func(id, name, usb string, cols, rotation, size int, slots []byte) *model {
		m := &model{ID: id, Name: name, USB: strings.Fields(usb), Columns: cols, Rotation: rotation, packet: 1024, Buttons: []string{}, Dials: []string{}}
		for i, slot := range slots {
			m.Screens = append(m.Screens, screen{int(slot), size, size})
			m.codes = append(m.codes, byte(i+1))
		}
		list = append(list, m)
		return m
	}
	seq := func(n int) []byte {
		b := make([]byte, n)
		for i := range b {
			b[i] = byte(i + 1)
		}
		return b
	}
	buttons := func(m *model, names []string, keys ...byte) { m.Buttons = names; m.codes = append(m.codes, keys...) }
	dial := func(m *model, name string, left, press byte) {
		m.Dials = append(m.Dials, name)
		m.codes = append(m.codes, left, press, left+1)
	}
	rows := []byte{11, 12, 13, 14, 15, 6, 7, 8, 9, 10, 1, 2, 3, 4, 5}
	bottom := []string{"Left button", "Middle button", "Right button"}
	n3 := add("n3", "N3", "6603:1003 6602:1003 6603:1002 6602:1002 6602:1000 6602:2929 1500:3001 eeef:2929 5548:1001", 3, 90, 64, seq(6))
	buttons(n3, bottom, 0x25, 0x30, 0x31)
	dial(n3, "Top dial", 0x50, 0x35)
	dial(n3, "Left dial", 0x90, 0x33)
	dial(n3, "Right dial", 0x60, 0x34)
	n1 := add("n1", "N1", "6603:1000 6603:1011", 3, 0, 96, seq(17))
	for i := 15; i < 17; i++ {
		n1.Screens[i] = screen{i + 1, 80, 80}
		n1.codes[i] = byte(30 + i - 15)
	}
	n1.DialScreen = &screen{18, 80, 80}
	dial(n1, "Dial", 0x32, 0x23)
	for _, pro := range []bool{false, true} {
		id, name, ids := "n4", "N4", "6602:1001 6603:1007"
		if pro {
			id, name, ids = "n4pro", "N4 Pro", "5548:1008 5548:1021 5548:1023"
		}
		m := add(id, name, ids, 5, 180, 112, rows[:14])
		for i := 10; i < 14; i++ {
			m.Screens[i] = screen{i - 9, 176, 112}
			m.codes[i] = byte(0x40 + i - 10)
		}
		buttons(m, []string{"Swipe left", "Swipe right"}, 0x38, 0x39)
		dial(m, "Dial 1", 0xa0, 0x37)
		dial(m, "Dial 2", 0x50, 0x35)
		dial(m, "Dial 3", 0x90, 0x33)
		dial(m, "Dial 4", 0x70, 0x36)
	}
	m18 := add("m18", "M18", "6603:1009 6603:1012 5548:1000", 5, 0, 64, rows)
	buttons(m18, bottom, 0x25, 0x30, 0x31)
	m3 := add("m3", "M3", "5548:1020 5548:1032", 5, 270, 96, rows)
	dial(m3, "Dial 1", 0xa0, 0x37)
	dial(m3, "Dial 2", 0x90, 0x33)
	dial(m3, "Dial 3", 0x50, 0x35)
	add("293", "293", "5500:1001", 5, 180, 100, rows).packet = 512
	add("293v3", "293 V2.5 / V3", "6603:1005 6603:1006 6603:1010", 5, 180, 112, rows)
	side := []byte{13, 10, 7, 4, 1, 16, 14, 11, 8, 5, 2, 17, 15, 12, 9, 6, 3, 18}
	for _, m := range []*model{
		add("293s", "293S", "5548:6670", 6, 270, 85, side),
		add("293sv3", "293S V3", "6603:1014 6602:1014 1500:3003", 6, 270, 96, side),
	} {
		if m.ID == "293s" {
			m.packet = 512
		}
		m.codes = slices.Clone(side)
		for _, i := range []int{5, 11, 17} {
			m.Screens[i] = screen{int(side[i]), 80, 80}
		}
	}
	xl := add("xl", "XL", "5548:1028 5548:1031", 8, 180, 80, seq(32))
	for i := range xl.Screens {
		xl.Screens[i].Slot = 25 - (i/8)*8 + i%8
	}
	switches := []string{"Switch 1 left", "Switch 1 press", "Switch 1 right", "Switch 2 left", "Switch 2 press", "Switch 2 right"}
	buttons(xl, switches, 0x21, 0x22, 0x23, 0x24, 0x25, 0x26)
	mini := add("mini", "Mini / Mini W", "5548:1036 5548:1037", 3, 270, 64, seq(6))
	buttons(mini, switches, 0x24, 0x25, 0x26, 0x21, 0x22, 0x23)
	k := add("k1pro", "K1 Pro", "6603:1015 6603:1019 5548:1025", 3, 90, 64, []byte{5, 3, 1, 6, 4, 2})
	k.report = 4
	dial(k, "Dial 1", 0x50, 0x25)
	dial(k, "Dial 2", 0x60, 0x30)
	dial(k, "Dial 3", 0x90, 0x31)
	add("h1pro", "H1 Pro / Pro E", "5548:1030 5548:1033", 4, 270, 64, seq(12))
	return list
}

var models = makeModels()

func byName(name string) *model {
	if name == "" {
		return models[0]
	}
	for _, m := range models {
		if m.ID == name {
			return m
		}
	}
	return nil
}
func byUSB(id string) *model {
	for _, m := range models {
		if slices.Contains(m.USB, id) {
			return m
		}
	}
	return nil
}
func matchID(path string) string {
	path = strings.ToLower(path)
	for _, m := range models {
		for _, id := range m.USB {
			if strings.Contains(path, "vid_"+id[:4]+"&pid_"+id[5:]) {
				return id
			}
		}
	}
	return ""
}
