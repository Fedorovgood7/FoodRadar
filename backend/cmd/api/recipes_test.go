package main

import (
	"testing"
	"time"
)

func TestMatch(t *testing.T) {
	n := 1.
	milk := 50.
	today := 0
	expired := -1
	q := request{Servings: 1, Equipment: []string{"Духовка"}, Lots: []stock{
		{"Яйца", "шт.", &n, false, &today}, {"Яйца", "шт.", &n, false, nil}, {"Молоко", "мл", &milk, false, nil}}}
	check := func(rank int) {
		t.Helper()
		if got := match(menu[0], q); got.rank != rank {
			t.Fatalf("got %v", got)
		}
	}
	check(1)
	if len(match(menu[0], q).Soon) != 1 {
		t.Fatal("urgent")
	}
	q.Lots[2].Quantity = nil
	check(2)
	if match(menu[0], q).Score != nil {
		t.Fatal("unknown quantity")
	}
	q.Lots[1].Days = &expired
	check(4)
	q.Equipment = []string{}
	check(5)
	q.Lots[1].Days = nil
	q.Equipment = nil
	check(3)
	q.Equipment = []string{"Плита"}
	q.Servings = 2
	check(4)
	q.Servings = 1
	q.Lots[2].Quantity = &milk
	for _, p := range menu[0].Parts[2:] {
		q.Lots = append(q.Lots, stock{p.Name, p.Unit, &p.Amount, false, nil})
	}
	check(0)
}

func TestReplacementIsLocal(t *testing.T) {
	r := match(menu[0], request{Servings: 2, Cream: true})
	if r.Parts[1].Name != "Сливки" || r.Parts[1].Amount != 100 || r.Nutrition != nil || menu[0].Parts[1].Name != "Молоко" {
		t.Fatal("invalid substitution")
	}
}

func TestAllEquipment(t *testing.T) {
	q := request{Servings: 1, Equipment: []string{"Плита"}}
	if match(menu[5], q).rank != 5 {
		t.Fatal("blender required")
	}
	q.Equipment = append(q.Equipment, "Блендер")
	if match(menu[5], q).rank == 5 {
		t.Fatal("all tools available")
	}
}

func TestExpiredRights(t *testing.T) {
	original := menu
	defer func() { menu = original }()
	menu = []recipe{{Until: "2026-06-03"}, {Until: "2026-06-04"}, {}}
	if got := visible(time.Date(2026, 6, 4, 1, 0, 0, 0, time.UTC)); len(got) != 2 {
		t.Fatal(got)
	}
}
