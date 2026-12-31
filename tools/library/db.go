package main

import (
	"archive/zip"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"unicode"
)

type record struct{ Title, Genre, Developer, Publisher, Year, Players string }
type index struct {
	names map[string]*record
	crcs  map[uint32]*record
}
type reader []byte

func (p *reader) take(n int) []byte { v := (*p)[:n]; *p = (*p)[n:]; return v }
func (p *reader) num(n int) int {
	a := 0
	for _, v := range p.take(n) {
		a = a*256 + int(v)
	}
	return a
}
func (p *reader) val() string {
	t := p.num(1)
	switch {
	case t < 128:
		return strconv.Itoa(t)
	case t >= 160 && t < 192:
		return string(p.take(t - 160))
	case t == 192 || t == 194 || t == 195:
		return ""
	case t >= 196 && t <= 198:
		return string(p.take(p.num(1 << (t - 196))))
	case t >= 204 && t <= 211:
		return strconv.Itoa(p.num(1 << ((t - 204) % 4)))
	case t >= 217 && t <= 219:
		return string(p.take(p.num(1 << (t - 217))))
	case t >= 224:
		return strconv.Itoa(t - 256)
	}
	panic("invalid field")
}

var suffix = regexp.MustCompile(`(\s*[\[(][^\])]*[\])])+$`)
var prefix = regexp.MustCompile(`^[0-9]{3,5}[ .-]+([a-z])`)

func key(s string) string {
	s = strings.TrimSuffix(strings.ToLower(s), " # gba")
	s = suffix.ReplaceAllString(s, "")
	s = strings.TrimSuffix(strings.TrimPrefix(s, "the "), ", the")
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return r
		}
		return -1
	}, s)
}
func raw(s string) string { return "=" + strings.ToLower(s) }
func parse(data []byte) (db index, err error) {
	defer func() {
		if recover() != nil {
			err = fmt.Errorf("invalid database")
		}
	}()
	if string(data[:7]) != "RARCHDB" {
		panic("header")
	}
	db = index{map[string]*record{}, map[uint32]*record{}}
	p := reader(data[16:])
	for count := 0; count < 160000; count++ {
		n := p.num(1)
		if n == 192 && len(db.names) > 0 {
			return db, nil
		}
		if n == 222 {
			n = p.num(2)
		} else if n >= 128 && n < 144 {
			n -= 128
		} else {
			panic("map")
		}
		if n > 128 {
			panic("size")
		}
		var a record
		var rom, crc string
		for i := 0; i < n; i++ {
			k, v := p.val(), p.val()
			switch k {
			case "name":
				a.Title = v
			case "genre":
				a.Genre = v
			case "developer":
				a.Developer = v
			case "publisher":
				a.Publisher = v
			case "releaseyear":
				a.Year = v
			case "users":
				a.Players = v
			case "rom_name":
				rom = v
			case "crc":
				crc = v
			}
		}
		if a.Title == "" {
			continue
		}
		db.names[raw(a.Title)] = &a
		if rom != "" {
			db.names[raw(strings.TrimSuffix(rom, filepath.Ext(rom)))] = &a
		}
		if len(crc) == 4 {
			db.crcs[binary.BigEndian.Uint32([]byte(crc))] = &a
		}
		k := key(a.Title)
		if k != "" && (db.names[k] == nil || strings.Contains(a.Title, "(USA)")) {
			db.names[k] = &a
		}
	}
	panic("too many records")
}
func checksum(path string, db index) *record {
	ext := strings.ToLower(filepath.Ext(path))
	if ext == ".zip" {
		z, e := zip.OpenReader(path)
		if e != nil {
			return nil
		}
		defer z.Close()
		if len(z.File) == 1 {
			return db.crcs[z.File[0].CRC32]
		}
		return nil
	}
	if ext != ".nes" && ext != ".sfc" && ext != ".gba" && ext != ".gb" && ext != ".gbc" && ext != ".md" {
		return nil
	}
	f, e := os.Open(path)
	if e != nil {
		return nil
	}
	defer f.Close()
	st, e := f.Stat()
	if e != nil || st.Size() > 33554432 {
		return nil
	}
	h := crc32.NewIEEE()
	if _, e = io.Copy(h, f); e == nil {
		if a := db.crcs[h.Sum32()]; a != nil {
			return a
		}
	}
	if ext == ".nes" {
		f.Seek(16, 0)
		h.Reset()
		if _, e = io.Copy(h, f); e == nil {
			return db.crcs[h.Sum32()]
		}
	}
	return nil
}
