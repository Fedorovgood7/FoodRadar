package main

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"foodradar/internal/catalog"
	"github.com/go-chi/chi/v5"
	"math"
	"net/http"
	"slices"
	"sort"
	"time"
)

var devices = catalog.Devices

type recipe = catalog.Recipe

//go:embed catalog.json
var published []byte
var menu = func() []recipe {
	var recipes []recipe
	if err := json.Unmarshal(published, &recipes); err != nil {
		panic(err)
	}
	return recipes
}()

type stock struct {
	Canonical, Unit string
	Quantity        *float64
	Approximate     bool
	Days            *int
}
type request struct {
	Cream     bool
	Lots      []stock
	Equipment []string
	Servings  int
}
type result struct {
	recipe
	Group, ToolNote string
	Soon            []string
	Score           *int
	rank            int
	value           float64
}

func match(d recipe, q request) result {
	d.Parts = slices.Clone(d.Parts)
	if q.Cream && d.ID == 0 && len(d.Steps) > 1 && len(d.Parts) > 1 && d.Parts[1].Name == "Молоко" {
		d.Steps = slices.Clone(d.Steps)
		d.Steps[1] = "Взбейте яйца со сливками. Добавьте шпинат и томаты."
		d.Parts[1].Name = "Сливки"
		d.Nutrition = nil
	}
	out := result{recipe: d}
	unknown := false
	total := 0
	for j := range out.Parts {
		p := &out.Parts[j]
		p.Amount *= float64(q.Servings)
		have := 0.
		unsure, soon := false, false
		for _, l := range q.Lots {
			if l.Canonical != p.Name || l.Unit != p.Unit || l.Days != nil && *l.Days < 0 {
				continue
			}
			if l.Quantity == nil || l.Approximate {
				unsure = true
				continue
			}
			have += *l.Quantity
			if l.Days != nil && *l.Days <= 2 {
				soon = true
			}
		}
		if soon && p.Weight > 0 {
			out.Soon = append(out.Soon, p.Name)
		}
		total += p.Weight
		out.value += float64(p.Weight) * min(1, have/p.Amount)
		switch {
		case have >= p.Amount:
			p.Note = "Есть"
		case p.Weight == 0:
			p.Note = "По желанию"
		case unsure:
			p.Note = "Уточните остаток"
			unknown = true
			out.rank = max(2, out.rank)
		default:
			p.Note = fmt.Sprintf("Не хватает %g %s", p.Amount-have, p.Unit)
			out.rank = max(1, out.rank)
			if p.Weight >= 3 {
				out.rank = max(4, out.rank)
			}
		}
	}
	if len(d.Tools) > 0 {
		if q.Equipment == nil {
			out.ToolNote = "Техника не проверена"
			out.rank = max(3, out.rank)
		} else if d.ToolMode == "all" && slices.ContainsFunc(d.Tools, func(t string) bool { return !slices.Contains(q.Equipment, t) }) {
			out.ToolNote = "Нужна вся указанная техника"
			out.rank = 5
		} else if !slices.ContainsFunc(d.Tools, func(t string) bool { return slices.Contains(q.Equipment, t) }) {
			out.ToolNote = "Нет подходящей техники"
			out.rank = 5
		}
	}
	out.Group = []string{"Можно приготовить сейчас", "Почти всё есть", "Уточните количество", "Проверьте технику", "Не хватает важного продукта", "Нужна техника"}[out.rank]
	out.value /= float64(total)
	if !unknown {
		v := int(math.Round(out.value * 100))
		out.Score = &v
	}
	return out
}
func visible(now time.Time) []recipe {
	today := now.UTC().Format(time.DateOnly)
	items := make([]recipe, 0, len(menu))
	for _, d := range menu {
		if d.Until == "" || d.Until >= today {
			items = append(items, d)
		}
	}
	return items
}
func registerRecipes(r chi.Router) {
	send := func(w http.ResponseWriter, x any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(x)
	}
	r.Get("/equipment", func(w http.ResponseWriter, r *http.Request) { send(w, devices) })
	r.Get("/recipes", func(w http.ResponseWriter, r *http.Request) { send(w, visible(time.Now())) })
	r.Get("/recipes/{id}", func(w http.ResponseWriter, r *http.Request) {
		for _, d := range visible(time.Now()) {
			if fmt.Sprint(d.ID) == chi.URLParam(r, "id") {
				send(w, d)
				return
			}
		}
		http.NotFound(w, r)
	})
	r.Post("/recipes/match", func(w http.ResponseWriter, r *http.Request) {
		var q request
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 1<<20)).Decode(&q) != nil || q.Servings < 1 || q.Servings > 12 {
			http.Error(w, "Проверьте порции", 422)
			return
		}
		list := make([]result, 0, len(menu))
		for _, d := range visible(time.Now()) {
			list = append(list, match(d, q))
		}
		sort.SliceStable(list, func(i, j int) bool {
			a, b := list[i], list[j]
			if a.rank != b.rank {
				return a.rank < b.rank
			}
			return a.value > b.value
		})
		send(w, list)
	})
}
