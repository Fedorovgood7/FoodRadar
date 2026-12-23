package main

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"io"
	"net/http"
	"strings"
	"time"
)

func validCode(s string) bool {
	switch len(s) {
	case 8, 12, 13, 14:
	default:
		return false
	}
	sum := 0
	for i := range s {
		if s[i] < '0' || s[i] > '9' {
			return false
		}
		sum += int(s[i]-'0') * (1 + 2*((len(s)-1-i)%2))
	}
	return sum%10 == 0
}

var catalogClient = &http.Client{Timeout: 5 * time.Second}

func lookup(w http.ResponseWriter, r *http.Request) {
	code := chi.URLParam(r, "code")
	if !validCode(code) {
		http.Error(w, "Проверьте цифры штрихкода", 422)
		return
	}
	url := "https://world.openfoodfacts.org/api/v3/product/" + code + ".json?fields=product_name_ru,product_name,brands,nutriments,nutrition_data_per"
	req, _ := http.NewRequestWithContext(r.Context(), "GET", url, nil)
	req.Header.Set("User-Agent", "FoodRadar/0.1 (https://github.com/Fedorovgood7/FoodRadar)")
	resp, err := catalogClient.Do(req)
	fail := func() {
		http.Error(w, "Каталог недоступен. Введите данные вручную.", 503)
	}
	missing := func() {
		http.Error(w, "Товар не найден. Введите данные вручную.", 404)
	}
	if err != nil {
		fail()
		return
	}
	defer resp.Body.Close()
	if resp.StatusCode == 404 {
		missing()
		return
	}
	if resp.StatusCode != 200 {
		fail()
		return
	}
	var doc struct {
		Product struct {
			Name       string `json:"product_name"`
			Ru         string `json:"product_name_ru"`
			Brands     string
			Basis      string `json:"nutrition_data_per"`
			Nutriments map[string]any
		}
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&doc) != nil {
		fail()
		return
	}
	p := doc.Product
	name := strings.TrimSpace(p.Ru)
	if name == "" {
		name = strings.TrimSpace(p.Name)
	}
	if name == "" {
		missing()
		return
	}
	values := make([]any, 4)
	for i, k := range []string{"energy-kcal", "proteins", "fat", "carbohydrates"} {
		if v, ok := p.Nutriments[k+"_100g"].(float64); ok && v >= 0 {
			values[i] = v
		}
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]any{"code": code, "name": name, "brand": p.Brands, "nutrients": values, "basis": p.Basis})
}
