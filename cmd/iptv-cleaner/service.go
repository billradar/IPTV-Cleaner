package main

import (
	"bytes"
	"context"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"os/exec"
	"os/signal"
	"path/filepath"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"time"
)

const maxList = 8 << 20
const maxSample = 2 << 20

type config struct {
	Sources               []string `json:"sources"`
	EPGSources            []string `json:"epg_sources"`
	Listen                string   `json:"listen"`
	DataDir               string   `json:"data_dir"`
	IntervalSeconds       int      `json:"interval_seconds"`
	Workers               int      `json:"workers"`
	MaxSnapshotAgeSeconds int      `json:"max_snapshot_age_seconds"`
	RefreshTimeoutSeconds int      `json:"refresh_timeout_seconds"`
}

func loadConfig(path string) (config, error) {
	c := config{Listen: "127.0.0.1:8080", DataDir: "./data", IntervalSeconds: 3600, Workers: 4, MaxSnapshotAgeSeconds: 21600, RefreshTimeoutSeconds: 7200}
	configurePlatform(&c, runtime.GOOS)
	f, err := os.Open(path)
	if err != nil {
		return c, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 65537))
	if err != nil || len(b) > 65536 {
		return c, errors.New("invalid config size")
	}
	d := json.NewDecoder(bytes.NewReader(b))
	d.DisallowUnknownFields()
	if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF {
		return c, errors.New("invalid configuration")
	}
	if len(c.Sources) == 0 || len(c.Sources) > 32 || c.Workers < 1 || c.Workers > 16 || c.IntervalSeconds < 60 || c.IntervalSeconds > 86400 || c.DataDir == "" || c.MaxSnapshotAgeSeconds < 60 || c.MaxSnapshotAgeSeconds > 604800 || c.RefreshTimeoutSeconds < 60 || c.RefreshTimeoutSeconds > 86400 {
		return c, errors.New("configuration values outside supported limits")
	}
	if len(c.EPGSources) > 8 {
		return c, errors.New("too many EPG sources")
	}
	for _, s := range append(append([]string{}, c.Sources...), c.EPGSources...) {
		if _, err := safeURL(s); err != nil {
			return c, errors.New("invalid source URL")
		}
	}
	return c, nil
}

var blocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("100.64.0.0/10"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.0.170/31"), netip.MustParsePrefix("192.0.2.0/24"), netip.MustParsePrefix("192.88.99.0/24"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("240.0.0.0/4"),
	netip.MustParsePrefix("2001::/23"), netip.MustParsePrefix("2001:db8::/32"),
	netip.MustParsePrefix("2002::/16"), netip.MustParsePrefix("3fff::/20"),
}

func allowedIP(ip netip.Addr) bool {
	ip = ip.Unmap()
	if !ip.IsGlobalUnicast() || ip.IsPrivate() || ip.IsLoopback() || ip.IsLinkLocalUnicast() {
		return false
	}
	if ip.Is6() && !netip.MustParsePrefix("2000::/3").Contains(ip) {
		return false
	}
	for _, p := range blocked {
		if p.Contains(ip) {
			return false
		}
	}
	return true
}
func safeURL(s string) (*url.URL, error) {
	u, e := url.Parse(s)
	if e != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
		return nil, errors.New("unsupported URL")
	}
	if u.Hostname() == "localhost" || strings.HasSuffix(strings.ToLower(u.Hostname()), ".localhost") {
		return nil, errors.New("local hostname blocked")
	}
	if ip, e := netip.ParseAddr(u.Hostname()); e == nil && !allowedIP(ip) {
		return nil, errors.New("non-public address blocked")
	}
	if p := u.Port(); p != "" && p != "80" && p != "443" && p != "8080" && p != "8443" {
		return nil, errors.New("unsupported port")
	}
	return u, nil
}
func publicClient() *http.Client {
	d := net.Dialer{Timeout: 5 * time.Second}
	return checkedClient(net.DefaultResolver.LookupNetIP, d.DialContext)
}
func checkedClient(resolve func(context.Context, string, string) ([]netip.Addr, error), dial func(context.Context, string, string) (net.Conn, error)) *http.Client {
	tr := &http.Transport{Proxy: nil, MaxIdleConns: 16, MaxIdleConnsPerHost: 2, MaxConnsPerHost: 2, IdleConnTimeout: 30 * time.Second, TLSHandshakeTimeout: 5 * time.Second, ResponseHeaderTimeout: 8 * time.Second, MaxResponseHeaderBytes: 65536}
	tr.DialContext = func(ctx context.Context, network, address string) (net.Conn, error) {
		host, port, e := net.SplitHostPort(address)
		if e != nil {
			return nil, e
		}
		ips, e := resolve(ctx, "ip", host)
		if e != nil {
			return nil, errors.New("DNS failed")
		}
		for _, ip := range ips {
			if !allowedIP(ip) {
				return nil, errors.New("non-public address blocked")
			}
		}
		for _, ip := range ips {
			if conn, e := dial(ctx, network, net.JoinHostPort(ip.String(), port)); e == nil {
				return conn, nil
			}
		}
		return nil, errors.New("connection failed")
	}
	return &http.Client{Transport: tr, Timeout: 15 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error {
		// Go may otherwise copy a private signed subscription query to another host.
		r.Header.Del("Referer")
		if len(via) >= 4 {
			return errors.New("too many redirects")
		}
		if _, e := safeURL(r.URL.String()); e != nil {
			return e
		}
		if len(via) > 0 && via[len(via)-1].URL.Scheme == "https" && r.URL.Scheme != "https" {
			return errors.New("TLS downgrade blocked")
		}
		return nil
	}}
}
func download(ctx context.Context, client *http.Client, address string, limit int, truncate bool) ([]byte, *url.URL, error) {
	u, e := safeURL(address)
	if e != nil {
		return nil, nil, e
	}
	r, e := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if e != nil {
		return nil, nil, errors.New("request failed")
	}
	r.Header.Set("User-Agent", "IPTV-Cleaner/0.1")
	resp, e := client.Do(r)
	if e != nil {
		return nil, nil, errors.New("fetch failed")
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, nil, fmt.Errorf("HTTP status %d", resp.StatusCode)
	}
	b, e := io.ReadAll(io.LimitReader(resp.Body, int64(limit)+1))
	if e != nil {
		// Continuous transport streams may never close; retain a bounded partial sample only for probe requests.
		if !truncate || len(b) < 188*20 || ctx.Err() != nil || !isTransportSample(b) {
			return nil, nil, errors.New("read failed")
		}
	}
	if len(b) > limit {
		if !truncate {
			return nil, nil, errors.New("response too large")
		}
		b = b[:limit]
	}
	return b, resp.Request.URL, nil
}
func fetchEntries(ctx context.Context, client *http.Client, address string) ([]entry, error) {
	b, base, e := download(ctx, client, address, maxList, false)
	if e != nil {
		return nil, e
	}
	// Resolve relative URLs without rewriting signed absolute URLs.
	lines := strings.Split(string(b), "\n")
	for i, l := range lines {
		s := strings.TrimSpace(l)
		if s == "" || strings.HasPrefix(s, "#") || strings.HasPrefix(s, "\uFEFF") {
			continue
		}
		u, e := url.Parse(s)
		if e != nil {
			return nil, errors.New("invalid playlist URI")
		}
		if !u.IsAbs() {
			lines[i] = base.ResolveReference(u).String()
		}
	}
	es, e := parsePlaylist(strings.NewReader(strings.Join(lines, "\n")), true)
	if e != nil {
		return nil, errors.New("invalid IPTV playlist")
	}
	return es, nil
}
func splitInfo(s string) (string, string) {
	quoted := false
	for i, c := range s {
		if c == '"' {
			quoted = !quoted
		}
		if c == ',' && !quoted {
			return s[:i], strings.TrimSpace(s[i+1:])
		}
	}
	return s, ""
}
func attribute(s, key string) string {
	// Parse only quoted attributes with a token boundary.
	needle := key + "=\""
	for i := 0; i < len(s); {
		j := strings.Index(s[i:], needle)
		if j < 0 {
			return ""
		}
		j += i
		k := j + len(needle)
		end := strings.IndexByte(s[k:], '"')
		if end < 0 {
			return ""
		}
		if j > 0 && (s[j-1] == ' ' || s[j-1] == '\t') {
			return s[k : k+end]
		}
		i = k + end + 1
	}
	return ""
}
func norm(s string) string { return strings.ToLower(strings.Join(strings.Fields(s), " ")) }
func channelKey(e entry) string {
	attrs, name := splitInfo(e.info)
	id := norm(attribute(attrs, "tvg-id"))
	if id != "" {
		return "id:" + id
	}
	if name == "" {
		return "url:" + e.address
	}
	// Keep regions/categories distinct in the fallback.
	return "name:" + norm(attribute(attrs, "group-title")) + "\x00" + norm(name)
}
func candidateKey(e entry) string {
	return channelKey(e) + "\x00" + e.address + "\x00" + strings.Join(e.options, "\n")
}

func mediaSample(ctx context.Context, client *http.Client, address string, depth int) ([]byte, error) {
	if depth > 2 {
		return nil, errors.New("HLS nesting limit")
	}
	b, base, e := download(ctx, client, address, maxSample, true)
	if e != nil {
		return nil, e
	}
	if !bytes.HasPrefix(bytes.TrimSpace(b), []byte("#EXTM3U")) {
		return b, nil
	}
	if len(b) > 256<<10 {
		return nil, errors.New("HLS manifest too large")
	}
	var last string
	var variants []variantCandidate
	var pendingBandwidth int64
	pendingVariant := false
	isMaster := false
	for _, l := range strings.Split(string(b), "\n") {
		l = strings.TrimSpace(l)
		if strings.HasPrefix(l, "#EXT-X-ENDLIST") || strings.HasPrefix(l, "#EXT-X-BYTERANGE") || strings.HasPrefix(l, "#EXT-X-MAP") || strings.HasPrefix(l, "#EXT-X-KEY") || strings.HasPrefix(l, "#EXT-X-SESSION-KEY") {
			return nil, errors.New("unsupported or ended HLS")
		}
		if strings.HasPrefix(l, "#EXT-X-STREAM-INF:") {
			isMaster = true
			pendingVariant = true
			pendingBandwidth = hlsBandwidth(l)
			continue
		}
		if l != "" && !strings.HasPrefix(l, "#") {
			last = l
			if pendingVariant {
				variants = append(variants, variantCandidate{l, pendingBandwidth})
				pendingVariant = false
			}
		}
	}
	if isMaster {
		sort.SliceStable(variants, func(i, j int) bool { return variants[i].bandwidth > variants[j].bandwidth })
		for i, v := range variants {
			if i >= 3 {
				break
			}
			if sample, err := resolveMedia(ctx, client, base, v.uri, depth); err == nil && isTransportSample(sample) {
				return sample, nil
			}
		}
		return nil, errors.New("no supported HLS variant")
	}
	if last == "" {
		return nil, errors.New("empty HLS")
	}
	return resolveMedia(ctx, client, base, last, depth)
}

type quality struct {
	pixels  int
	latency time.Duration
}

func verifySample(ctx context.Context, b []byte) (int, error) {
	// Force MPEG-TS demuxing and pipe-only I/O. Never give FFmpeg remote URLs.
	release, err := mediaPermit(ctx)
	if err != nil {
		return 0, err
	}
	defer release()
	probe := helper(ctx, "ffprobe", "-v", "error", "-protocol_whitelist", "pipe", "-f", "mpegts", "-max_alloc", "67108864", "-probesize", "2097152", "-analyzeduration", "3000000", "-select_streams", "v:0", "-show_entries", "stream=width,height", "-of", "json", "pipe:0")
	probe.Stdin = bytes.NewReader(b)
	raw, e := probe.Output()
	if e != nil {
		return 0, errors.New("media metadata unavailable")
	}
	var meta struct{ Streams []struct{ Width, Height int } }
	if json.Unmarshal(raw, &meta) != nil || len(meta.Streams) == 0 {
		return 0, errors.New("video unavailable")
	}
	v := meta.Streams[0]
	if v.Width < 1 || v.Height < 1 || v.Width > 8192 || v.Height > 8192 {
		return 0, errors.New("unsupported dimensions")
	}
	cmd := helper(ctx, "ffmpeg", "-nostdin", "-v", "error", "-protocol_whitelist", "pipe", "-f", "mpegts", "-threads", "1", "-max_alloc", "67108864", "-i", "pipe:0", "-map", "0:v:0", "-frames:v", "2", "-threads", "1", "-progress", "pipe:1", "-f", "null", "-")
	cmd.Stdin = bytes.NewReader(b)
	out, e := cmd.Output()
	if e != nil {
		return 0, errors.New("decode failed")
	}
	for _, line := range strings.Split(string(out), "\n") {
		if strings.HasPrefix(line, "frame=") {
			n, _ := strconv.Atoi(strings.TrimSpace(strings.TrimPrefix(line, "frame=")))
			if n >= 2 {
				return v.Width * v.Height, nil
			}
		}
	}
	return 0, errors.New("fewer than two decoded frames")
}
func probe(ctx context.Context, client *http.Client, e entry) (quality, error) {
	if len(e.options) > 0 {
		return quality{}, errors.New("playback options not supported by service probes")
	}
	ctx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	start := time.Now()
	b, err := mediaSample(ctx, client, e.address, 0)
	if err != nil {
		return quality{}, err
	}
	latency := time.Since(start)
	pixels, err := verifySample(ctx, b)
	return quality{pixels, latency}, err
}

type result struct {
	e  entry
	q  quality
	ok bool
}

func selectBest(rs []result) []entry {
	best := map[string]result{}
	for _, r := range rs {
		if !r.ok {
			continue
		}
		k := channelKey(r.e)
		old, exists := best[k]
		if !exists || r.q.pixels > old.q.pixels || (r.q.pixels == old.q.pixels && (r.q.latency < old.q.latency || (r.q.latency == old.q.latency && r.e.address < old.e.address))) {
			best[k] = r
		}
	}
	keys := make([]string, 0, len(best))
	for k := range best {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	es := make([]entry, 0, len(keys))
	for _, k := range keys {
		es = append(es, best[k].e)
	}
	return es
}
func publish(path string, es []entry) error {
	if len(es) == 0 {
		return errors.New("no verified candidates")
	}
	f, e := os.CreateTemp(filepath.Dir(path), ".playlist-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if _, e = fmt.Fprintln(f, "#EXTM3U"); e != nil {
		return e
	}
	for _, x := range es {
		if _, e = fmt.Fprintln(f, x.info); e != nil {
			return e
		}
		for _, o := range x.options {
			if _, e = fmt.Fprintln(f, o); e != nil {
				return e
			}
		}
		if _, e = fmt.Fprintln(f, x.address); e != nil {
			return e
		}
	}
	if e = f.Sync(); e != nil {
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func refresh(ctx context.Context, c config, client *http.Client, path string) (int, error) {
	var es []entry
	seen := map[string]bool{}
	failedSources := 0
	for _, source := range c.Sources {
		items, e := fetchEntries(ctx, client, source)
		if e != nil {
			failedSources++
			continue
		}
		for _, x := range items {
			k := candidateKey(x)
			if !seen[k] {
				seen[k] = true
				es = append(es, x)
				if len(es) > 20000 {
					return 0, errors.New("candidate limit exceeded")
				}
			}
		}
	}
	if failedSources == len(c.Sources) {
		return 0, errors.New("all sources unavailable; previous snapshot retained until expiry")
	}
	rs := make([]result, len(es))
	jobs := make(chan int)
	var wg sync.WaitGroup
	for i := 0; i < c.Workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for j := range jobs {
				q, e := probe(ctx, client, es[j])
				rs[j] = result{es[j], q, e == nil}
			}
		}()
	}
	send := true
	for j := range es {
		select {
		case jobs <- j:
		case <-ctx.Done():
			send = false
		}
		if !send {
			break
		}
	}
	close(jobs)
	wg.Wait()
	if ctx.Err() != nil {
		return 0, errors.New("refresh deadline exceeded; reduce candidate count or increase refresh timeout")
	}
	historyPath := filepath.Join(c.DataDir, "quality-history.sqlite3")
	history, err := loadSQLiteHistory(ctx, historyPath, filepath.Join(c.DataDir, "quality-history.json"))
	if err != nil {
		return 0, err
	}
	updateHistory(history, rs, time.Now())
	if err := saveSQLiteHistory(ctx, historyPath, history); err != nil {
		return 0, err
	}
	best := selectRanked(rs, history)
	if len(best) == 0 {
		if failedSources > 0 {
			return 0, errors.New("incomplete source refresh with no verified channels; prior snapshot expires normally")
		}
		if e := invalidateSnapshot(path); e != nil {
			return 0, e
		}
		return 0, errors.New("no verified channels; old snapshot invalidated")
	}
	if e := publish(path, best); e != nil {
		return 0, e
	}
	if e := os.Remove(path + ".invalid"); e != nil && !errors.Is(e, os.ErrNotExist) {
		return 0, e
	}
	epgFailed := false
	if len(c.EPGSources) > 0 {
		if err := refreshEPG(ctx, client, c.EPGSources, best, filepath.Join(c.DataDir, "epg.xml")); err != nil {
			epgFailed = true
			log.Print("EPG refresh failed; prior EPG withheld when out of sync")
		}
	}
	if failedSources > 0 || epgFailed {
		return len(best), errDegradedRefresh
	}
	return len(best), nil
}
func subscriptionHandler(path, token string) http.Handler {
	return freshSubscriptionHandler(path, token, 6*time.Hour)
}
func freshSubscriptionHandler(path, token string, maxAge time.Duration) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /best.m3u", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		f, e := os.Open(path)
		if e != nil {
			http.Error(w, "no snapshot", 503)
			return
		}
		defer f.Close()
		stat, e := f.Stat()
		if e != nil {
			http.Error(w, "snapshot unavailable", 503)
			return
		}
		if !freshSnapshot(stat.ModTime(), time.Now(), maxAge) {
			http.Error(w, "snapshot expired", 503)
			return
		}
		if invalidated(path) {
			http.Error(w, "snapshot invalidated", 503)
			return
		}
		w.Header().Set("Content-Type", "audio/x-mpegurl")
		w.Header().Set("Cache-Control", "private, no-store")
		w.Header().Set("X-Playlist-Generated", stat.ModTime().UTC().Format(time.RFC3339))
		http.ServeContent(w, r, "best.m3u", stat.ModTime(), f)
	})
	mux.HandleFunc("GET /epg.xml", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+token)) != 1 {
			http.Error(w, "unauthorized", 401)
			return
		}
		f, e := os.Open(filepath.Join(filepath.Dir(path), "epg.xml"))
		if e != nil {
			http.Error(w, "no EPG snapshot", 503)
			return
		}
		defer f.Close()
		stat, e := f.Stat()
		if e != nil {
			http.Error(w, "snapshot unavailable", 503)
			return
		}
		playlist, e := os.Stat(path)
		if e != nil || invalidated(path) || !freshSnapshot(playlist.ModTime(), time.Now(), maxAge) || stat.ModTime().Before(playlist.ModTime()) || !freshSnapshot(stat.ModTime(), time.Now(), maxAge) {
			http.Error(w, "EPG expired or out of sync", 503)
			return
		}
		w.Header().Set("Content-Type", "application/xml")
		w.Header().Set("Cache-Control", "private, no-store")
		http.ServeContent(w, r, "epg.xml", stat.ModTime(), f)
	})
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		if stat, e := os.Stat(path); e != nil || !freshSnapshot(stat.ModTime(), time.Now(), maxAge) || invalidated(path) {
			http.Error(w, "no fresh snapshot", 503)
			return
		}
		w.Write([]byte("fresh snapshot available\n"))
	})
	return mux
}
func serve(path string) error {
	c, e := loadConfig(path)
	if e != nil {
		return e
	}
	token := os.Getenv("IPTV_TOKEN")
	if len(token) < 24 {
		return errors.New("IPTV_TOKEN must contain at least 24 characters")
	}
	for _, bin := range []string{"ffmpeg", "ffprobe", "sqlite3"} {
		if _, e := exec.LookPath(bin); e != nil {
			return errors.New("FFmpeg, FFprobe and sqlite3 required")
		}
	}
	if e = os.MkdirAll(c.DataDir, 0700); e != nil {
		return e
	}
	if runtime.GOOS == "android" {
		if err := prepareAndroid(c.DataDir); err != nil {
			return err
		}
	}
	listener, err := net.Listen("tcp", c.Listen)
	if err != nil {
		return err
	}
	defer listener.Close()
	target := filepath.Join(c.DataDir, "best.m3u")
	client := publicClient()
	defer client.CloseIdleConnections()
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	stopped := make(chan struct{})
	admin := newAdmin(c)
	go func() {
		defer close(stopped)
		for ctx.Err() == nil {
			admin.begin()
			cycle, stop := context.WithTimeout(ctx, time.Duration(c.RefreshTimeoutSeconds)*time.Second)
			n, e := refresh(cycle, c, client, target)
			stop()
			admin.finish(n, e)
			if errors.Is(e, errDegradedRefresh) {
				log.Printf("published %d channels with unavailable upstream sources or EPG", n)
			} else if e != nil {
				log.Print("refresh failed; previous snapshot retained or invalidated")
			} else {
				log.Printf("published %d channels", n)
			}
			select {
			case <-ctx.Done():
				return
			case <-admin.trigger:
			case <-time.After(time.Duration(c.IntervalSeconds) * time.Second):
			}
		}
	}()
	server := &http.Server{Addr: c.Listen, Handler: admin.handler(freshSubscriptionHandler(target, token, time.Duration(c.MaxSnapshotAgeSeconds)*time.Second), token), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 10 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 16384}
	done := make(chan error, 1)
	go func() { done <- server.Serve(listener) }()
	select {
	case err = <-done:
		cancel()
	case <-ctx.Done():
		grace, stop := context.WithTimeout(context.Background(), 5*time.Second)
		if server.Shutdown(grace) != nil {
			_ = server.Close()
		}
		stop()
		err = <-done
	}
	<-stopped
	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}
	return err
}
