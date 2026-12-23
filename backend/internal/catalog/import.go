// Package catalog converts the reviewed FoodRadar JSON-LD profile into immutable recipe snapshots.
package catalog

import (
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"math"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

var Devices = []string{"Плита", "Духовка", "Микроволновка", "Аэрогриль", "Мультиварка", "Блендер", "Миксер", "Гриль"}

type Part struct {
	Name, Unit string
	Amount     float64
	Weight     int
	Note       string
}
type Recipe struct {
	Until                                                  string `json:",omitempty"`
	ID                                                     int
	Title, Description                                     string
	Prep, Cook                                             int
	Nutrition                                              []int
	Parts                                                  []Part
	Tools, Steps                                           []string
	ToolMode, Image, Source, URL, NutritionSource, Quality string
	Tile, Grid                                             int
}
type Raw struct {
	Type                                                                                string `json:"@type"`
	Identifier, Name, Description, PrepTime, CookTime, Image, ToolMode, NutritionSource string
	Tile, RecipeYield                                                                   int
	RecipeIngredient, RecipeInstructions, Tool                                          []string
	Weights, Nutrition                                                                  []int
}
type Ingredient struct{ Name, Unit string }

var dictionary = func() map[string]Ingredient {
	out := map[string]Ingredient{}
	for _, row := range []string{
		"шт.|Яйца|яйцо|яиц", "мл|Молоко|молока", "г|Томаты|томатов|помидоры|помидоров|помидор", "г|Шпинат|шпината", "г|Творог|творога", "г|Мука|муки", "г|Пенне", "г|Шампиньоны|шампиньонов", "мл|Сливки|сливок", "г|Огурцы|огурцов", "г|Фета|феты", "г|Черника|черники", "г|Сметана|сметаны", "г|Овсяные хлопья|овсянки|овсянка|овсяных хлопьев", "г|Банан|банана", "г|Морковь|моркови", "г|Картофель|картошка|картошки|картофеля", "г|Лук|лука", "мл|Вода|воды", "г|Гречка|гречки", "мл|Растительное масло|растительного масла", "г|Кабачок|кабачка"} {
		f := strings.Split(row, "|")
		for _, v := range f[1:] {
			out[key(v)] = Ingredient{f[1], f[0]}
		}
	}
	return out
}()

func clean(s string) string { return strings.Join(strings.Fields(s), " ") }
func key(s string) string   { return strings.ReplaceAll(strings.ToLower(clean(s)), "ё", "е") }

var duration = regexp.MustCompile(`^PT([0-9]{1,4})M$`)

func minutes(s string) int {
	m := duration.FindStringSubmatch(s)
	if m == nil {
		return -1
	}
	n, _ := strconv.Atoi(m[1])
	return n
}
func Normalize(line string, weight, yield int) (Part, error) {
	f := strings.Fields(key(line))
	bad := fmt.Errorf("проверьте ингредиент и единицу: %q", line)
	if len(f) < 3 || yield <= 0 || !slices.Contains([]int{0, 1, 2, 3, 5}, weight) {
		return Part{}, bad
	}
	n, e := strconv.ParseFloat(strings.ReplaceAll(f[0], ",", "."), 64)
	if e != nil || math.IsNaN(n) || n <= 0 {
		return Part{}, bad
	}
	unit := strings.TrimSuffix(f[1], ".")
	switch unit {
	case "кг":
		n *= 1000
		unit = "г"
	case "л":
		n *= 1000
		unit = "мл"
	case "шт":
		unit = "шт."
	case "гр":
		unit = "г"
	}
	item, ok := dictionary[strings.Join(f[2:], " ")]
	if !ok || item.Unit != unit || n > 1e6 {
		return Part{}, bad
	}
	n = math.Round(n/float64(yield)*1000) / 1000
	if n == 0 {
		return Part{}, bad
	}
	return Part{item.Name, unit, n, weight, ""}, nil
}
func Convert(x Raw, grid int) (Recipe, error) {
	id, err := strconv.Atoi(x.Identifier)
	d := Recipe{ID: id, Title: clean(x.Name), Description: clean(x.Description), Prep: minutes(x.PrepTime), Cook: minutes(x.CookTime), Image: x.Image, Tile: x.Tile, Grid: grid, Tools: x.Tool, ToolMode: x.ToolMode, Nutrition: x.Nutrition, NutritionSource: clean(x.NutritionSource)}
	fail := func(msg string) (Recipe, error) { return Recipe{}, fmt.Errorf("%s", msg) }
	if err != nil || id < 0 || id > 1e9 || strconv.Itoa(id) != x.Identifier || x.Type != "Recipe" || d.Title == "" || d.Description == "" {
		return fail("нет корректного ID, названия или описания")
	}
	if d.Prep < 0 || d.Cook < 0 || d.Prep+d.Cook <= 0 || x.RecipeYield <= 0 || x.RecipeYield > 100 {
		return fail("время или выход")
	}
	if grid < 1 || grid > 10 || x.Tile < 0 || x.Tile >= grid*grid {
		return fail("иллюстрация")
	}
	if x.Tool == nil || x.ToolMode != "any" && x.ToolMode != "all" {
		return fail("не указаны требования к технике")
	}
	for _, t := range d.Tools {
		if !slices.Contains(Devices, t) {
			return fail("неизвестная техника")
		}
	}
	if len(x.RecipeIngredient) != len(x.Weights) {
		return fail("не указаны роли")
	}
	total := 0
	seen := map[string]bool{}
	for i, line := range x.RecipeIngredient {
		p, e := Normalize(line, x.Weights[i], x.RecipeYield)
		if e != nil {
			return Recipe{}, e
		}
		if seen[p.Name] {
			return fail("повтор ингредиента: " + p.Name)
		}
		seen[p.Name] = true
		total += p.Weight
		d.Parts = append(d.Parts, p)
	}
	if total == 0 {
		return fail("нет обязательного состава")
	}
	for _, step := range x.RecipeInstructions {
		if len([]rune(clean(step))) < 8 {
			return fail("пустой или короткий шаг")
		}
		d.Steps = append(d.Steps, clean(step))
	}
	if len(d.Steps) < 2 {
		return fail("нужно минимум два шага")
	}
	if d.NutritionSource == "" || d.Nutrition != nil && len(d.Nutrition) != 4 {
		return fail("проверьте источник и значения КБЖУ")
	}
	for _, v := range d.Nutrition {
		if v < 0 || v > 10000 {
			return fail("значение КБЖУ вне диапазона")
		}
	}
	d.Quality = "Проверены состав и шаги"
	if d.Nutrition == nil {
		d.Quality += " · КБЖУ не указаны"
	}
	return d, nil
}
func Hash(b []byte) string { return fmt.Sprintf("%x", sha256.Sum256(b)) }
func fingerprint(d Recipe) string {
	lines := []string{}
	for _, p := range d.Parts {
		lines = append(lines, fmt.Sprint(p.Name, " ", p.Amount, p.Unit))
	}
	slices.Sort(lines)
	b, _ := json.Marshal([]any{lines, key(strings.Join(d.Steps, " "))})
	return Hash(b)
}
func Similar(a, b Recipe) string {
	if fingerprint(a) == fingerprint(b) {
		return "duplicate"
	}
	if key(a.Title) == key(b.Title) {
		return "review"
	}
	shared := 0
	for _, p := range a.Parts {
		for _, q := range b.Parts {
			if p.Name == q.Name {
				shared++
			}
		}
	}
	if shared >= 2 && shared*5 >= 4*(len(a.Parts)+len(b.Parts)-shared) {
		return "review"
	}
	return ""
}
