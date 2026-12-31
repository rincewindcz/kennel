// Linux GA36-MB input calibration service. The UI never supplies device paths.
package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

const profile = "/etc/kennel-pad.conf"
const socket = "/run/kennel-pad.sock"

type Abs struct{ Value, Min, Max, Fuzz, Flat, Res int32 }
type Corr struct {
	C          [8]int32
	Prec, Kind int16
}
type Config [11]int // four centers, four radii, deadzone, sensitivity %, fuzz
var factory = Config{127, 127, 127, 127, 127, 127, 127, 127, 2, 100, 15}
var axes = [4]byte{0, 1, 3, 4}

type Pad struct {
	ev, js *os.File
	cfg    Config
}

func must(e error) {
	if e != nil {
		panic(e)
	}
}
func ioctl(f *os.File, n uintptr, p unsafe.Pointer) error {
	_, _, e := syscall.Syscall(syscall.SYS_IOCTL, f.Fd(), n, uintptr(p))
	if e != 0 {
		return e
	}
	return nil
}
func open(path string) *os.File {
	f, e := os.OpenFile("/dev/input/"+filepath.Base(path), os.O_RDWR|syscall.O_NONBLOCK, 0)
	must(e)
	return f
}
func device() *Pad {
	files, _ := filepath.Glob("/sys/class/input/input*/name")
	for _, file := range files {
		name, _ := os.ReadFile(file)
		if strings.TrimSpace(string(name)) != "GA36-MB Gamepad" {
			continue
		}
		dir := filepath.Dir(file)
		events, _ := filepath.Glob(dir + "/event*")
		js, _ := filepath.Glob(dir + "/js*")
		if len(events) != 1 || len(js) != 1 {
			continue
		}
		p := &Pad{open(events[0]), open(js[0]), factory}
		var count byte
		var mapping [64]byte
		must(ioctl(p.js, 0x80016a11, unsafe.Pointer(&count)))
		must(ioctl(p.js, 0x80406a32, unsafe.Pointer(&mapping)))
		if count != 4 || [4]byte(mapping[:4]) != axes {
			panic("unexpected GA36 axis layout")
		}
		return p
	}
	panic("GA36-MB Gamepad missing")
}
func parse(s string) (Config, error) {
	var c Config
	bad := errors.New("invalid calibration")
	fields := strings.Fields(s)
	if len(fields) != len(c) {
		return c, bad
	}
	for i, t := range fields {
		n, e := strconv.ParseInt(t, 10, 16)
		if e != nil {
			return c, bad
		}
		c[i] = int(n)
	}
	for i := 0; i < 4; i++ {
		if c[i] < 96 || c[i] > 158 || c[i+4] < 56 || c[i+4] > 127 || c[i]-c[i+4] < 0 || c[i]+c[i+4] > 255 {
			return c, bad
		}
	}
	if c[8] < 0 || c[8] > 20 || c[9] < 100 || c[9] > 150 || c[10] < 0 || c[10] > 15 {
		return c, bad
	}
	return c, nil
}
func (c Config) text() string { return strings.Trim(fmt.Sprint([11]int(c)), "[]") }
func (c Config) axis(i int, v Abs) (Abs, Corr) {
	mid, r, flat := int32(c[i]), int32(c[i+4]*100/c[9]), int32(c[8])
	v.Min = mid - r
	v.Max = mid + r
	v.Flat = flat
	v.Fuzz = int32(c[10])
	k := int32(1<<29) / (r - flat)
	if c == factory {
		v.Max = 255
		k = 4364804
	}
	return v, Corr{[8]int32{mid - flat, mid + flat, k, k}, int16(v.Fuzz), 1}
}
func (p *Pad) read() (a [4]Abs, e error) {
	for i, b := range axes {
		e = ioctl(p.ev, 0x80184540+uintptr(b), unsafe.Pointer(&a[i]))
		if e != nil {
			return
		}
	}
	return
}
func (p *Pad) write(a [4]Abs, c [4]Corr) error {
	for i, b := range axes {
		if e := ioctl(p.ev, 0x401845c0+uintptr(b), unsafe.Pointer(&a[i])); e != nil {
			return e
		}
	}
	return ioctl(p.js, 0x40246a21, unsafe.Pointer(&c))
}
func persist(c Config) error {
	f, e := os.CreateTemp("/etc", ".kennel-pad-")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	_, e = fmt.Fprintln(f, c.text())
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
	return os.Rename(f.Name(), profile)
}
func (p *Pad) apply(cfg Config, save bool) error {
	old, e := p.read()
	if e != nil {
		return e
	}
	var prev [4]Corr
	if e = ioctl(p.js, 0x80246a22, unsafe.Pointer(&prev)); e != nil {
		return e
	}
	a, c := old, prev
	for i, v := range a {
		if v.Min < 0 || v.Max > 255 || v.Max-v.Min < 70 {
			return errors.New("unknown range")
		}
		a[i], c[i] = cfg.axis(i, v)
	}
	e = p.write(a, c)
	if e == nil && save {
		e = persist(cfg)
	}
	if e != nil {
		must(p.write(old, prev))
		return e
	}
	p.cfg = cfg
	return nil
}
func (p *Pad) serve(conn net.Conn) {
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(time.Second))
	line, e := bufio.NewReader(io.LimitReader(conn, 128)).ReadString('\n')
	if e != nil {
		return
	}
	switch {
	case line == "read\n":
	case line == "reset\n":
		if p.apply(factory, true) != nil {
			return
		}
	case strings.HasPrefix(line, "save "):
		c, err := parse(line[5:])
		if err != nil || p.apply(c, true) != nil {
			return
		}
	default:
		return
	}
	a, e := p.read()
	if e != nil {
		return
	}
	fmt.Fprintln(conn, a[0].Value, a[1].Value, a[2].Value, a[3].Value, p.cfg.text())
}
func main() {
	if len(os.Args) == 2 && os.Args[1] == "status" {
		c, e := net.DialTimeout("unix", socket, time.Second)
		must(e)
		defer c.Close()
		c.SetDeadline(time.Now().Add(time.Second))
		fmt.Fprintln(c, "read")
		_, e = io.Copy(os.Stdout, c)
		must(e)
		return
	}
	p := device()
	data, e := os.ReadFile(profile)
	if e == nil {
		cfg, err := parse(string(data))
		must(err)
		must(p.apply(cfg, false))
	} else if !os.IsNotExist(e) {
		must(e)
	}
	gid, err := strconv.Atoi(os.Getenv("PAD_GID"))
	must(err)
	if gid <= 0 {
		panic("invalid player group")
	}
	listener, e := net.Listen("unix", socket)
	must(e)
	defer listener.Close()
	must(os.Chown(socket, 0, gid))
	must(os.Chmod(socket, 0660))
	for {
		conn, e := listener.Accept()
		must(e)
		p.serve(conn)
	}
}
