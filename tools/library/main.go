package main

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"time"
)

var root string

var data, home string
var systems map[string][4]string
var existing = map[string]string{}
var known = map[string]string{}
var added []string
var saves = map[string]string{}
var downloads, tries, nmeta, missing, failures, updates int
var online, preview bool
var log strings.Builder

func read(p string) []byte { b, _ := os.ReadFile(p); return b }
func unzip(p string) []byte {
	f, e := os.Open(p)
	if e != nil {
		return nil
	}
	defer f.Close()
	z, e := gzip.NewReader(f)
	if e != nil {
		return nil
	}
	defer z.Close()
	b, _ := io.ReadAll(z)
	return b
}
func atomic(p string, b []byte, onlyNew bool) error {
	if preview {
		return nil
	}
	if !onlyNew && bytes.Equal(read(p), b) {
		return nil
	}
	if e := os.MkdirAll(filepath.Dir(p), 0755); e != nil {
		return e
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".scrape-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = f.Write(b)
	if e == nil {
		e = f.Sync()
	}
	ce := f.Close()
	if e != nil {
		return e
	}
	if ce != nil {
		return ce
	}
	if onlyNew {
		if _, e = os.Stat(p); !os.IsNotExist(e) {
			return errors.New("already present")
		}
	}
	return os.Rename(f.Name(), p)
}
func must(e error) {
	if e != nil {
		panic(e)
	}
}
func art(p, sys, title string) error {
	path := "/libretro-thumbnails/" + strings.ReplaceAll(sys, " ", "_") + "/HEAD/Named_Boxarts/" + title + ".png"
	b, e := fetch(path, 6<<20)
	if e != nil {
		return e
	}
	cfg, e := png.DecodeConfig(bytes.NewReader(b))
	if e != nil || cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width*cfg.Height > 9000000 {
		return errors.New("invalid or oversized cover")
	}
	img, e := png.Decode(bytes.NewReader(b))
	if e != nil {
		return e
	}
	w, h := cfg.Width, cfg.Height
	if h > 320 {
		w = w * 320 / h
		h = 320
	}
	if w > 440 {
		h = h * 440 / w
		w = 440
	}
	if h < 1 || w < 1 {
		return errors.New("bad size")
	}
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, y, img.At(x*cfg.Width/w, y*cfg.Height/h))
		}
	}
	var buf bytes.Buffer
	if e = jpeg.Encode(&buf, dst, &jpeg.Options{Quality: 88}); e != nil {
		return e
	}
	return atomic(p, buf.Bytes(), true)
}
func fields(v ...string) string {
	var a []string
	for _, s := range v {
		if s != "" {
			a = append(a, strings.Join(strings.Fields(s), " "))
		}
	}
	return strings.Join(a, " | ")
}
func first(a ...string) string {
	for _, v := range a {
		if v != "" {
			return v
		}
	}
	return ""
}
func quote(s string) string { return "'" + strings.ReplaceAll(s, "'", "'\\''") + "'" }
func scan(d string) {
	rule := systems[d]
	sys := rule[0]
	dir := home + "/roms/" + d
	entries, e := os.ReadDir(dir)
	if os.IsNotExist(e) {
		return
	}
	must(e)
	if len(entries) == 0 {
		return
	}
	fmt.Println("Scanning", d)
	pics := map[string]bool{}
	images, e := os.ReadDir(home + "/art/" + d)
	if e != nil && !os.IsNotExist(e) {
		panic(e)
	}
	for _, x := range images {
		n := strings.ToLower(x.Name())
		ext := filepath.Ext(n)
		if ext == ".jpg" || ext == ".png" || ext == ".jpeg" {
			pics[strings.TrimSuffix(n, ext)] = true
		}
	}
	titles := map[string]string{}
	for _, n := range strings.Split(string(unzip(data+"/"+sys+".gz")), "\n") {
		if n == "" {
			continue
		}
		titles[raw(n)] = n
		k := key(n)
		if k != "" && (titles[k] == "" || strings.Contains(n, "(USA)")) {
			titles[k] = n
		}
	}
	extra := map[string]map[string]string{}
	json.Unmarshal(unzip(data+"/"+d+".meta.gz"), &extra)
	file := data + "/" + sys + ".rdb"
	db, err := parse(read(file))
	if online && !refreshed[sys] && failures < 3 {
		refreshed[sys] = true
		stamp := data + "/" + sys + ".time"
		var last int64
		fmt.Sscan(string(read(stamp)), &last)
		if now().Unix()-last > 30*86400 {
			fmt.Println(" Checking updated metadata...")
			b, e := fetch("/libretro/libretro-database/master/rdb/"+sys+".rdb", 16<<20)
			if e == nil {
				fresh, t := parse(b)
				e = t
				if t == nil && len(fresh.names) >= len(db.names)*8/10 {
					if !bytes.Equal(b, read(file)) {
						must(atomic(file, b, false))
						updates++
					}
					db = fresh
					err = nil
					must(atomic(stamp, []byte(fmt.Sprint(now().Unix())), false))
				}
			}
			if e != nil {
				failures++
				fmt.Fprintln(&log, sys, e)
			} else {
				failures = 0
			}
		}
	}
	if err != nil {
		fmt.Fprintln(&log, sys, err)
	}
	var guide strings.Builder
	named := d == "psx" || d == "mame" || d == "neogeo" || strings.HasPrefix(d, "cps")
	for _, x := range entries {
		fn := x.Name()
		ext := filepath.Ext(fn)
		if x.IsDir() || strings.HasPrefix(fn, ".") || len(ext) < 2 || !strings.Contains(";"+rule[1]+";", ";"+strings.ToLower(ext[1:])+";") || strings.ContainsAny(fn, "\r\n\t") {
			continue
		}
		stem := strings.TrimSuffix(fn, ext)
		id := d + "/" + stem
		registerSave(d, stem)
		if d == "neogeo" && stem == "neogeo" {
			continue
		}
		path := dir + "/" + fn
		exists := pics[strings.ToLower(stem)]
		ref := known[id]
		label := existing[id]
		simple := prefix.ReplaceAllString(strings.ToLower(stem), "$1")
		a := db.names[raw(stem)]
		if ref != "" && db.names[raw(ref)] != nil {
			a = db.names[raw(ref)]
		}
		if a == nil && !exists && ref == "" && !named {
			a = checksum(path, db)
		}
		risky := strings.Contains(strings.ToLower(stem), "hack") || strings.Contains(strings.ToLower(stem), "(pd)")
		if a == nil && !risky {
			for _, q := range []string{ref, label, stem, simple} {
				if len(key(q)) >= 3 {
					a = db.names[key(q)]
					if a != nil {
						break
					}
				}
			}
		}
		if a == nil {
			a = &record{}
		}
		title := first(label, ref, a.Title, stem)
		if named && label == "" && rule[3] != "" && len(existing) > 0 {
			display := strings.Join(strings.Fields(title), " ")
			if display == "" || strings.ContainsAny(display, "\r\n") {
				continue
			}
			command := strings.Replace(rule[3], "%s", quote(root+"roms/"+d+"/"+fn), 1)
			added = append(added, fmt.Sprintf("[ENTRY]\nCATEGORY=%s\nNAME=%s [%s]\nART=%sart/%s.jpg\nCOMMAND=%s\n", rule[2], display, fn, root, id, command))
		}
		m := extra[stem]
		info := fields(first(a.Genre, m["genre"]), first(a.Developer, m["developer"]), first(a.Publisher, m["publisher"]), first(a.Year, m["releaseyear"], m["releasedate"]))
		players := first(a.Players, m["players"])
		if players != "" {
			info = fields(info, "Players "+players)
		}
		if info != "" || m["desc"] != "" || title != stem {
			nmeta++
			for _, k := range []string{path, home + "/art/" + id + ".jpg"} {
				fmt.Fprintf(&guide, "%s\t%s\t%s\t%s\n", k, fields(title), info, fields(m["desc"]))
			}
		}
		if exists {
			continue
		}
		box := ""
		for _, q := range []string{ref, stem, a.Title, label, simple} {
			if q == "" {
				continue
			}
			box = titles[raw(q)]
			if box == "" && !risky && len(key(q)) >= 3 {
				box = titles[key(q)]
			}
			if box != "" {
				break
			}
		}
		if box == "" && len(titles) == 0 && a.Title != "" && !risky {
			box = a.Title
		}
		if box != "" && online && tries < 100 && failures < 3 {
			tries++
			fmt.Printf(" Cover %d: %.39s\n", tries, box)
			e := art(home+"/art/"+id+".jpg", sys, box)
			time.Sleep(400 * time.Millisecond)
			if e == nil {
				downloads++
				failures = 0
				pics[strings.ToLower(stem)] = true
				continue
			}
			failures++
			fmt.Fprintln(&log, id, e)
		}
		missing++
		fmt.Fprintln(&log, "Missing:", id)
	}
	if guide.Len() > 0 {
		must(atomic(home+"/.config/kennel/metadata/"+d+".tsv", []byte(guide.String()), false))
	}
}

var refreshed = map[string]bool{}

func main() {
	runtime.GOMAXPROCS(2)
	debug.SetMemoryLimit(72 << 20)
	if len(os.Args) < 3 {
		panic("home and data path required")
	}
	home = filepath.Clean(os.Args[1])
	root = home + "/"
	data = os.Args[2]
	preview = len(os.Args) > 3 && os.Args[3] == "test"
	must(json.Unmarshal(read(data+"/systems.json"), &systems))
	if b := unzip(data + "/known.gz"); len(b) > 0 {
		must(json.Unmarshal(b, &known))
	}
	base := read(home + "/.config/kennel/ga36-v1/games.puppy")
	for _, block := range strings.Split(string(base), "[ENTRY]\n")[1:] {
		var name string
		for _, l := range strings.Split(block, "\n") {
			if strings.HasPrefix(l, "NAME=") {
				name = l[5:]
			}
			if strings.HasPrefix(l, "ART="+root+"art/") {
				existing[strings.TrimSuffix(strings.TrimPrefix(l, "ART="+root+"art/"), ".jpg")] = name
				break
			}
		}
	}
	if len(base) > 0 && len(existing) == 0 && bytes.Contains(base, []byte("[ENTRY]")) {
		panic("Base catalog unavailable; no changes made")
	}
	if !preview && len(os.Args) == 3 {
		if e := internet(); e != nil {
			fmt.Println(e)
		} else {
			online = true
		}
	}
	var dirs []string
	for d, spec := range systems {
		if d == "" || d == "." || d == ".." || strings.ContainsAny(d+spec[0], "/\\\r\n\t") {
			panic("invalid system")
		}
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, d := range dirs {
		scan(d)
		runtime.GC()
	}
	writeSaveIndex()
	sort.Strings(added)
	if len(added) > 0 {
		must(atomic(home+"/.local/share/applications/ga36-additions.puppy", []byte(strings.Join(added, "\n")), false))
	}
	summary := fmt.Sprintf("Metadata: %d | Covers added: %d\nMissing art: %d | DB updates: %d\nAdditional named entries: %d\n", nmeta, downloads, missing, updates, len(added))
	must(atomic(home+"/.config/kennel/library-scan.log", []byte(summary+"\n"+log.String()), false))
	fmt.Print(summary)
	if failures >= 3 {
		fmt.Println("Network errors. See ~/.config/kennel/library-scan.log.")
	}
	if tries == 100 {
		fmt.Println("100 cover attempts. Run again for more.")
	}
}
