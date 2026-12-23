package main

import (
	"encoding/json"
	"foodradar/internal/catalog"
	"os"
	"testing"
	"time"
)

func TestRights(t *testing.T) {
	b := []byte("original")
	s := source{Name: "example", URL: "https://example.org", Evidence: "test", Store: true, Publish: true, Text: true, SHA256: catalog.Hash(b)}
	if !s.allowed(b, time.Now()) || s.allowed([]byte("changed"), time.Now()) {
		t.Fatal("version binding")
	}
	s.Until = "2000-01-01"
	if s.allowed(b, time.Now()) {
		t.Fatal("expired")
	}
	s.Until = ""
	s.Text = false
	if s.allowed(b, time.Now()) {
		t.Fatal("unlicensed")
	}
}
func TestBatch(t *testing.T) {
	t.Chdir("../..")
	var sources []source
	b, e := os.ReadFile("data/sources.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &sources); e != nil {
		t.Fatal(e)
	}
	menu, log, e := build(append(sources, sources[0]))
	if e != nil || len(menu) < 13 || log[len(log)-1].Status != "duplicate" {
		t.Fatal(e, len(menu), log)
	}
	sources[0].Images = nil
	menu, _, e = build(sources[:1])
	if e != nil || len(menu) != 0 {
		t.Fatal("missing image permissions")
	}
	var rows []catalog.Raw
	b, e = os.ReadFile("data/originals.json")
	if e != nil {
		t.Fatal(e)
	}
	if e = json.Unmarshal(b, &rows); e != nil {
		t.Fatal(e)
	}
	rows[0].RecipeInstructions = nil
	if _, e = catalog.Convert(rows[0], 2); e == nil {
		t.Fatal("missing steps")
	}
}
