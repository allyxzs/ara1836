package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestHealthDemoAnalyze(t *testing.T) {
	srv := httptest.NewServer(handler())
	defer srv.Close()
	resp, err := http.Get(srv.URL + "/api/health")
	if err != nil {
		t.Fatal(err)
	}
	buf := make([]byte, 200)
	m, _ := resp.Body.Read(buf)
	if got := string(buf[:m]); got != `{"ok":true,"agente":"ara1836","porta":18360}` {
		t.Fatalf("health = %s", got)
	}
	resp, _ = http.Get(srv.URL + "/api/demo")
	buf = make([]byte, 4096)
	m, _ = resp.Body.Read(buf)
	if !strings.Contains(string(buf[:m]), `"score"`) {
		t.Fatal("demo missing score")
	}
	resp, _ = http.Post(srv.URL+"/api/analyze", "application/json",
		strings.NewReader(`{"reference":"2026-12-18T18:00","hours_since_last":3,"checkins":[],"contacts":["a","b"],"documents":[]}`))
	if resp.StatusCode != 200 {
		t.Fatalf("analyze status %d", resp.StatusCode)
	}
	resp, _ = http.Get(srv.URL + "/")
	buf = make([]byte, 65536)
	m, _ = resp.Body.Read(buf)
	if !strings.Contains(string(buf[:m]), "ARA 1836") {
		t.Fatal("page missing title")
	}
}
