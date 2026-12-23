package main

import (
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"math"
	"net/http"
	"slices"
	"sort"
)

var devices = []string{"Плита", "Духовка", "Микроволновка", "Аэрогриль", "Мультиварка", "Блендер", "Миксер", "Гриль"}

type part struct {
	Name, Unit string
	Amount     float64
	Weight     int
	Note       string
}
type recipe struct {
	ID                 int
	Title, Description string
	Prep, Cook         int
	Nutrition          []int
	Parts              []part
	Tools, Steps       []string
}

var menu = []recipe{
	{0, "Омлет со шпинатом и томатами", "Нежный омлет с сочными томатами и свежей зеленью.", 5, 10, []int{256, 18, 16, 10},
		[]part{{"Яйца", "шт.", 2, 5, ""}, {"Молоко", "мл", 50, 3, ""}, {"Шпинат", "г", 30, 2, ""}, {"Томаты", "г", 80, 2, ""}}, []string{"Плита", "Духовка"},
		[]string{"Промойте овощи и шпинат. Нарежьте томаты небольшими дольками.", "Взбейте яйца с молоком. Добавьте шпинат и томаты.", "На плите готовьте в антипригарной сковороде под крышкой на слабом огне до полного схватывания. В духовке запекайте в форме при 180 °C около 15–20 минут до готовности."}},
	{1, "Сырники с черникой", "Творожные сырники с прохладной сметаной и ягодами.", 10, 15, []int{342, 26, 14, 28},
		[]part{{"Творог", "г", 150, 5, ""}, {"Яйца", "шт.", 1, 3, ""}, {"Мука", "г", 30, 3, ""}, {"Черника", "г", 25, 1, ""}, {"Сметана", "г", 30, 0, ""}}, []string{"Плита"},
		[]string{"Разомните творог вилкой. Добавьте яйцо и муку и перемешайте.", "Влажными руками сформируйте небольшие плоские сырники.", "На антипригарной сковороде обжарьте с двух сторон на умеренном огне. Доведите под крышкой до готовности. Подайте с вымытыми ягодами и по желанию со сметаной."}},
	{2, "Пенне с грибами", "Паста в сливочном соусе с обжаренными шампиньонами.", 5, 15, []int{460, 16, 16, 63},
		[]part{{"Пенне", "г", 90, 5, ""}, {"Шампиньоны", "г", 100, 3, ""}, {"Сливки", "мл", 60, 3, ""}}, []string{"Плита"},
		[]string{"Отварите пенне в воде по инструкции на упаковке. Слейте воду.", "Очистите и нарежьте грибы. Обжарьте на сухой сковороде до испарения влаги и подрумянивания.", "Влейте сливки и прогрейте до лёгкого загустения. Перемешайте с пенне."}},
	{3, "Салат с фетой", "Хрустящие огурцы, спелые томаты и солоноватая фета.", 10, 0, []int{184, 8, 12, 11},
		[]part{{"Огурцы", "г", 100, 3, ""}, {"Томаты", "г", 120, 3, ""}, {"Фета", "г", 50, 5, ""}}, nil,
		[]string{"Вымойте и обсушите овощи.", "Нарежьте огурцы и томаты крупными кусочками и переложите в миску.", "Раскрошите фету сверху и аккуратно перемешайте перед подачей."}},
}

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
	if q.Cream && d.ID == 0 {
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
func registerRecipes(r chi.Router) {
	send := func(w http.ResponseWriter, x any) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(x)
	}
	r.Get("/equipment", func(w http.ResponseWriter, r *http.Request) { send(w, devices) })
	r.Get("/recipes", func(w http.ResponseWriter, r *http.Request) { send(w, menu) })
	r.Get("/recipes/{id}", func(w http.ResponseWriter, r *http.Request) {
		for _, d := range menu {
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
		var list []result
		for _, d := range menu {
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
