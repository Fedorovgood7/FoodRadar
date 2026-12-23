// Run from backend/. Only the project registry can authorize publication.
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"foodradar/internal/catalog"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"time"
)

type asset struct {
	Grid    int
	SHA256  string
	Publish bool
}
type source struct {
	ReviewedVariants                         map[string]string
	File, Name, URL, Evidence, SHA256, Until string
	Store, Text, Publish                     bool
	Images                                   map[string]asset
}
type decision struct{ File, ID, Status, Reason string }

var filename = regexp.MustCompile(`^[a-zA-Z0-9_-]+\.(json|png|webp|jpg)$`)

func (s source) allowed(data []byte, now time.Time) bool {
	u, e := url.Parse(s.URL)
	if e != nil || u.Scheme != "https" || u.Host == "" || s.Name == "" || s.Evidence == "" || !s.Store || !s.Text || !s.Publish || s.SHA256 != catalog.Hash(data) {
		return false
	}
	if s.Until != "" {
		end, err := time.Parse(time.DateOnly, s.Until)
		if err != nil || !now.Before(end.AddDate(0, 0, 1)) {
			return false
		}
	}
	return true
}
func build(sources []source) ([]catalog.Recipe, []decision, error) {
	menu := []catalog.Recipe{}
	var log []decision
	for _, s := range sources {
		if !filename.MatchString(s.File) || !s.Store {
			log = append(log, decision{s.File, "", "blocked", "нет разрешения на хранение или неверный путь"})
			continue
		}
		b, err := os.ReadFile(filepath.Join("data", s.File))
		if err != nil {
			return nil, nil, err
		}
		approved := s.allowed(b, time.Now())
		var rows []json.RawMessage
		if err = json.Unmarshal(b, &rows); err != nil {
			return nil, nil, err
		}
		checked := map[string]bool{}
		for _, raw := range rows {
			var x catalog.Raw
			report := func(status, msg string) { log = append(log, decision{s.File, x.Identifier, status, msg}) }
			if e := json.Unmarshal(raw, &x); e != nil {
				report("invalid", e.Error())
				continue
			}
			img := s.Images[x.Image]
			d, e := catalog.Convert(x, img.Grid)
			if e != nil {
				report("invalid", e.Error())
				continue
			}
			if !approved || !img.Publish || !filename.MatchString(x.Image) {
				report("blocked", "нет допуска текста, версии или изображения")
				continue
			}
			if !checked[x.Image] {
				file, e := os.ReadFile(filepath.Join("../frontend/public", x.Image))
				if e != nil || catalog.Hash(file) != img.SHA256 {
					report("blocked", "изображение отсутствует или изменено")
					continue
				}
				checked[x.Image] = true
			}
			d.Until = s.Until
			d.Source = s.Name
			d.URL = s.URL
			status, reason := "ready", d.Quality
			for _, prev := range menu {
				match := catalog.Similar(d, prev)
				if match == "duplicate" {
					status = "duplicate"
					reason = fmt.Sprintf("совпадение с ID %d", prev.ID)
					break
				}
				if d.ID == prev.ID || (match == "review" && s.ReviewedVariants[x.Identifier] != catalog.Hash(raw)) {
					status = "review"
					reason = fmt.Sprintf("проверить вариант ID %d", prev.ID)
				}
			}
			if status == "ready" {
				menu = append(menu, d)
			}
			if status == "review" {
				reason += " · SHA256 " + catalog.Hash(raw)
			}
			report(status, reason)
		}
	}
	slices.SortFunc(menu, func(a, b catalog.Recipe) int { return a.ID - b.ID })
	return menu, log, nil
}
func write(path string, b []byte) error {
	f, e := os.CreateTemp(filepath.Dir(path), ".import-*")
	if e != nil {
		return e
	}
	defer os.Remove(f.Name())
	if _, e = f.Write(b); e != nil {
		f.Close()
		return e
	}
	if e = f.Chmod(0644); e != nil {
		f.Close()
		return e
	}
	if e = f.Close(); e != nil {
		return e
	}
	return os.Rename(f.Name(), path)
}
func run() error {
	withdraw := flag.Bool("allow-removal", false, "allow removal of previously published IDs")
	publish := flag.Bool("publish", false, "replace embedded snapshot with approved records")
	check := flag.Bool("check", false, "verify current snapshot and rights")
	flag.Parse()
	if flag.NArg() != 0 || *check && *publish {
		return fmt.Errorf("use -publish or -check")
	}
	var sources []source
	registry, e := os.ReadFile("data/sources.json")
	if e != nil {
		return e
	}
	if e = json.Unmarshal(registry, &sources); e != nil {
		return e
	}
	menu, report, e := build(sources)
	if e != nil {
		return e
	}
	out, e := json.MarshalIndent(menu, "", "  ")
	if e != nil {
		return e
	}
	out = append(out, '\n')
	for _, r := range report {
		fmt.Printf("%s %s %s %s\n", r.File, r.ID, r.Status, r.Reason)
	}
	fmt.Printf("готово: %d\n", len(menu))
	const path = "cmd/api/catalog.json"
	if *check {
		old, e := os.ReadFile(path)
		if e != nil {
			return e
		}
		if !bytes.Equal(old, out) {
			return fmt.Errorf("catalog differs from approved versions")
		}
		return nil
	}
	log, _ := json.MarshalIndent(report, "", "  ")
	if e = write("data/review.json", append(log, '\n')); e != nil {
		return e
	}
	if *publish {
		if !*withdraw {
			var old []catalog.Recipe
			b, e := os.ReadFile(path)
			if e != nil && !os.IsNotExist(e) {
				return e
			}
			if e == nil {
				if e = json.Unmarshal(b, &old); e != nil {
					return e
				}
			}
			for _, prev := range old {
				if !slices.ContainsFunc(menu, func(d catalog.Recipe) bool { return prev.ID == d.ID }) {
					return fmt.Errorf("would remove ID %d; inspect review.json before -allow-removal", prev.ID)
				}
			}
		}
		return write(path, out)
	}
	return nil
}
func main() {
	if e := run(); e != nil {
		fmt.Fprintln(os.Stderr, e)
		os.Exit(1)
	}
}
