package server

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/joshhagel/tv-guide/internal/guide"
)

func TestHandleXMLTVServesPlainXML(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "xmltv.xml")
	body := []byte(`<?xml version="1.0" encoding="UTF-8"?>` + "\n" + `<tv source-info-name="test"></tv>` + "\n")
	if err := os.WriteFile(path, body, 0o644); err != nil {
		t.Fatal(err)
	}
	cache := guide.NewCache(path, time.Hour, 2*time.Hour, false, nil, nil, nil)
	if err := cache.LoadFromDisk(); err != nil {
		t.Fatal(err)
	}

	srv := New(cache)
	req := httptest.NewRequest(http.MethodGet, "/xmltv.xml", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		t.Fatalf("status = %d, want 200", res.StatusCode)
	}
	if ce := res.Header.Get("Content-Encoding"); ce != "" {
		t.Fatalf("Content-Encoding = %q, want empty (plain XML for Jellyfin)", ce)
	}
	ct := res.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/xml") {
		t.Fatalf("Content-Type = %q, want application/xml", ct)
	}
	got, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(body) {
		t.Fatalf("body mismatch:\n got %q\nwant %q", got, body)
	}
	// Gzip magic number must not appear — Jellyfin only decompresses .gz URLs.
	if len(got) >= 2 && got[0] == 0x1f && got[1] == 0x8b {
		t.Fatal("response looks gzip-compressed; Jellyfin would fail to parse /xmltv.xml")
	}
}

func TestHandleXMLTVNotReady(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "xmltv.xml")
	cache := guide.NewCache(path, time.Hour, 2*time.Hour, false, nil, nil, nil)

	srv := New(cache)
	req := httptest.NewRequest(http.MethodGet, "/xmltv.xml", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)

	res := rec.Result()
	defer res.Body.Close()
	if res.StatusCode != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", res.StatusCode)
	}
	if res.Header.Get("Retry-After") != "60" {
		t.Fatalf("Retry-After = %q, want 60", res.Header.Get("Retry-After"))
	}
}
