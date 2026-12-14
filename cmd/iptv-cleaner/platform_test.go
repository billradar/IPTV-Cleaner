package main

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"net"
	"net/http"
	"net/http/httptest"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func TestMobilePlatform(t *testing.T) {
	c := config{}
	configurePlatform(&c, "android")
	if c.Workers != 2 || c.IntervalSeconds != 7200 {
		t.Fatal("wrong mobile defaults")
	}
	dir := t.TempDir()
	t.Setenv("TMPDIR", "")
	t.Setenv("SQLITE_TMPDIR", "")
	t.Setenv("IPTV_TOKEN", "fixture-not-a-token")
	if err := prepareAndroid(dir); err != nil {
		t.Fatal(err)
	}
	tmp := filepath.Join(dir, "tmp")
	if os.TempDir() != tmp || os.Getenv("SQLITE_TMPDIR") != tmp {
		t.Fatal("temp path")
	}
	for _, kv := range helper(context.Background(), "sqlite3").Env {
		if strings.HasPrefix(kv, "IPTV_TOKEN=") {
			t.Fatal("leaked token")
		}
	}
	t.Setenv("TMPDIR", "relative/path")
	if prepareAndroid(dir) == nil {
		t.Fatal("accepted relative tmp path")
	}
}

func TestMobileNetwork(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	addresses, err := net.DefaultResolver.LookupIPAddr(ctx, "localhost")
	if err != nil || len(addresses) == 0 {
		t.Fatal("local resolver", err)
	}
	for _, addr := range []string{"127.0.0.1:0", "[::1]:0"} {
		l, e := net.Listen("tcp", addr)
		if e != nil {
			t.Fatal(e)
		}
		c, e := net.DialTimeout("tcp", l.Addr().String(), time.Second)
		l.Close()
		if e != nil {
			t.Fatal(e)
		}
		c.Close()
	}
	// No network fixture other than a local TLS server. Trust only the test cert
	// for the positive case; the normal system roots must reject it.
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	defer s.Close()
	resp, err := s.Client().Get(s.URL)
	if err != nil || resp.StatusCode != 204 {
		t.Fatal("fixture TLS", err)
	}
	resp.Body.Close()
	if r, err := (&http.Client{Transport: &http.Transport{}, Timeout: 5 * time.Second}).Get(s.URL); err == nil {
		r.Body.Close()
		t.Fatal("trusted unknown CA")
	}
	c := publicClient()
	defer c.CloseIdleConnections()
	tr := c.Transport.(*http.Transport)
	if conn, err := tr.DialContext(ctx, "tcp", "localhost:443"); err == nil || !strings.Contains(err.Error(), "non-public") {
		if conn != nil {
			conn.Close()
		}
		t.Fatal("private DNS answer", err)
	}
	req := func(raw string) *http.Request { u, _ := url.Parse(raw); return &http.Request{URL: u} }
	for _, dest := range []string{"http://[::1]/", "https://127.0.0.1/", "http://example.test/"} {
		if c.CheckRedirect(req(dest), []*http.Request{req("http://example.test/"), req("https://example.test/")}) == nil {
			t.Fatal("unsafe redirect")
		}
	}
}

// Validate every address before dialing any, including after a redirect.
// All sockets here terminate on a synthetic local test fixture.
func TestMobilePinnedDNS(t *testing.T) {
	public := netip.MustParseAddr("2606:4700:4700::1111")
	private := netip.MustParseAddr("::ffff:127.0.0.1")
	var lookups, dials, requests atomic.Int32
	fixture := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if r.TLS == nil || r.TLS.ServerName != "example.com" || r.Referer() != "" {
			t.Error("TLS identity or referer")
		}
		http.Redirect(w, r, "https://other.example.test/final", http.StatusFound)
	}))
	defer fixture.Close()
	client := checkedClient(func(_ context.Context, network, host string) ([]netip.Addr, error) {
		lookups.Add(1)
		if network != "ip" {
			t.Error("unexpected resolution")
		}
		if host == "example.com" {
			return []netip.Addr{public}, nil
		}
		return []netip.Addr{public, private}, nil
	}, func(ctx context.Context, network, addr string) (net.Conn, error) {
		dials.Add(1)
		if addr != net.JoinHostPort(public.String(), "443") {
			t.Error("did not pin address")
		}
		return new(net.Dialer).DialContext(ctx, network, fixture.Listener.Addr().String())
	})
	defer client.CloseIdleConnections()
	pool := x509.NewCertPool()
	pool.AddCert(fixture.Certificate())
	client.Transport.(*http.Transport).TLSClientConfig = &tls.Config{RootCAs: pool}
	_, _, err := download(context.Background(), client, "https://example.com/list?token=fixture", 512, false)
	if err == nil || lookups.Load() != 2 || dials.Load() != 1 || requests.Load() != 1 {
		t.Fatal("mixed answer reached dialer", lookups.Load(), dials.Load(), requests.Load())
	}
	req, _ := http.NewRequest("GET", "https://other.example.test/", nil)
	req.Header.Set("Referer", "https://example.com/list?token=fixture")
	if err := client.CheckRedirect(req, nil); err != nil || req.Referer() != "" {
		t.Fatal("redirect leaked referer")
	}
}
