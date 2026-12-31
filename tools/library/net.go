package main

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"time"
)

var client *http.Client
var now = time.Now

func gateway() string {
	data, _ := os.ReadFile("/proc/net/route")
	for _, line := range strings.Split(string(data), "\n") {
		a := strings.Fields(line)
		if len(a) < 4 || a[1] != "00000000" {
			continue
		}
		n, _ := strconv.ParseUint(a[2], 16, 32)
		if n > 0 {
			return net.IPv4(byte(n), byte(n>>8), byte(n>>16), byte(n>>24)).String()
		}
	}
	return ""
}
func internet() error {
	gw := gateway()
	if gw == "" {
		return errors.New("No route. Enable Ethernet tethering.")
	}
	d := net.Dialer{Timeout: 7 * time.Second}
	d.Resolver = &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, n, s string) (net.Conn, error) {
		return (&net.Dialer{Timeout: 3 * time.Second}).DialContext(ctx, n, net.JoinHostPort(gw, "53"))
	}}
	if time.Now().Year() < 2026 {
		for _, host := range []string{"time.cloudflare.com", "time.google.com"} {
			c, e := d.Dial("udp4", host+":123")
			if e != nil {
				continue
			}
			c.SetDeadline(time.Now().Add(3 * time.Second))
			q := make([]byte, 48)
			q[0] = 35
			rand.Read(q[40:])
			c.Write(q)
			r := make([]byte, 512)
			n, e := c.Read(r)
			c.Close()
			if e != nil || n < 48 || r[0]&7 != 4 || r[1] == 0 || r[1] > 15 || !bytes.Equal(r[24:32], q[40:]) {
				continue
			}
			t := time.Unix(int64(binary.BigEndian.Uint32(r[40:]))-2208988800, 0)
			if t.Year() >= 2026 && t.Year() <= 2035 {
				start := time.Now()
				now = func() time.Time { return t.Add(time.Since(start)) }
				break
			}
		}
		if now().Year() < 2026 {
			return errors.New("Network time unavailable. Offline scan only.")
		}
	}
	client = &http.Client{Timeout: 35 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }, Transport: &http.Transport{DialContext: func(ctx context.Context, n, a string) (net.Conn, error) { return d.DialContext(ctx, "tcp4", a) }, TLSClientConfig: &tls.Config{Time: now, MinVersion: tls.VersionTLS12}}}
	return nil
}
func fetch(path string, limit int64) ([]byte, error) {
	if client == nil {
		return nil, errors.New("offline")
	}
	u := url.URL{Scheme: "https", Host: "raw.githubusercontent.com", Path: path}
	req, _ := http.NewRequest("GET", u.String(), nil)
	req.Header.Set("User-Agent", "GA36-Kennel-Library/1.0")
	res, e := client.Do(req)
	if e != nil {
		return nil, e
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d", res.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(res.Body, limit+1))
	if int64(len(b)) > limit {
		return nil, errors.New("oversize")
	}
	return b, e
}
