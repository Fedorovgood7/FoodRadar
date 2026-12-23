package catalog

import "testing"

func TestNormalize(t *testing.T) {
	for _, s := range []string{"0,2 л МОЛОКА", "200 мл молоко"} {
		p, e := Normalize(s, 5, 2)
		if e != nil || p.Amount != 100 || p.Unit != "мл" || p.Name != "Молоко" {
			t.Fatal(s, p, e)
		}
	}
	for _, s := range []string{"100 г молока", "1 ложка муки", "0 мл молока", "1 г неизвестного"} {
		if _, e := Normalize(s, 5, 1); e == nil {
			t.Fatal(s)
		}
	}
}
func TestReview(t *testing.T) {
	a := Recipe{Title: "Первый", Parts: []Part{{Name: "Томаты", Amount: 100}, {Name: "Лук", Amount: 50}}, Steps: []string{"Нарезать овощи."}}
	b := a
	b.Title = "Второй"
	b.Parts = []Part{a.Parts[1], a.Parts[0]}
	if Similar(a, b) != "duplicate" {
		t.Fatal("order should not matter")
	}
	b.Steps = []string{"Запечь овощи."}
	if Similar(a, b) != "review" {
		t.Fatal("different method must be reviewed")
	}
}
