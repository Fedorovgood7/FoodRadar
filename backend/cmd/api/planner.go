package main

import (
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"net/http"
	"strconv"
	"strings"
	"time"
)

func planner(w http.ResponseWriter, r *http.Request, db *pgxpool.Pool, uid int64, in input) bool {
	path := strings.TrimPrefix(r.URL.Path, "/api/v1/")
	if strings.HasPrefix(path, "products/barcode/") {
		lookup(w, r)
		return true
	}
	ctx := r.Context()
	id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
	var data []byte
	var err error
	bad := func() bool { http.Error(w, "Проверьте значения", 422); return true }
	write := func(sql string, args ...any) { err = db.QueryRow(ctx, sql, args...).Scan(&id) }
	named := in.Name != "" && len([]rune(in.Name)) <= 200
	positive := in.Quantity != nil && *in.Quantity > 0 && *in.Quantity <= 1e8
	switch {
	case path == "me/shopping-lists" && r.Method == "GET":
		err = db.QueryRow(ctx, `SELECT json_build_object('lists',coalesce((SELECT json_agg(x ORDER BY id) FROM (
 SELECT l.id,l.name,coalesce((SELECT json_agg(i ORDER BY i.id) FROM shopping_items i WHERE i.list_id=l.id),'[]') AS items
 FROM shopping_lists l WHERE user_id=$1)x),'[]'),
 'minimums',coalesce((SELECT json_object_agg(ingredient,minimum) FROM pantry_minimums WHERE user_id=$1),'{}'))`, uid).Scan(&data)
	case path == "me/minimums":
		if in.Quantity == nil || *in.Quantity < 0 || *in.Quantity > 1e8 {
			return bad()
		}
		if *in.Quantity == 0 {
			_, err = db.Exec(ctx, "DELETE FROM pantry_minimums WHERE user_id=$1 AND ingredient=$2", uid, in.Ingredient)
		} else {
			write("INSERT INTO pantry_minimums SELECT $1,id,$3 FROM ingredients WHERE id=$2 ON CONFLICT(user_id,ingredient) DO UPDATE SET minimum=excluded.minimum RETURNING ingredient", uid, in.Ingredient, in.Quantity)
		}
	case strings.HasSuffix(path, "/items"):
		if !named || len(in.Amount) > 100 || len(in.Suggestion) > 300 {
			return bad()
		}
		_, err = db.Exec(ctx, `INSERT INTO shopping_items(list_id,name,amount,suggestion)
 SELECT id,$3,$4,nullif($5,'') FROM shopping_lists WHERE user_id=$1 AND id=$2 ON CONFLICT DO NOTHING`, uid, id, in.Name, in.Amount, in.Suggestion)
		if err == nil {
			err = db.QueryRow(ctx, "SELECT id FROM shopping_lists WHERE user_id=$1 AND id=$2", uid, id).Scan(&id)
		}
	case strings.HasPrefix(path, "me/shopping-items/"):
		if r.Method == "DELETE" {
			write("DELETE FROM shopping_items i USING shopping_lists l WHERE l.id=i.list_id AND l.user_id=$1 AND i.id=$2 RETURNING i.id", uid, id)
		} else if named && len(in.Amount) <= 100 {
			write("UPDATE shopping_items i SET name=$3,amount=$4,checked=$5 FROM shopping_lists l WHERE l.id=i.list_id AND l.user_id=$1 AND i.id=$2 RETURNING i.id", uid, id, in.Name, in.Amount, in.Checked)
		} else {
			return bad()
		}
	case strings.HasPrefix(path, "me/shopping-lists"):
		switch r.Method {
		case "DELETE":
			write("DELETE FROM shopping_lists WHERE user_id=$1 AND id=$2 RETURNING id", uid, id)
		case "POST":
			if !named {
				return bad()
			}
			write("INSERT INTO shopping_lists(user_id,name) VALUES($1,$2) RETURNING id", uid, in.Name)
		case "PATCH":
			if !named {
				return bad()
			}
			write("UPDATE shopping_lists SET name=$3 WHERE user_id=$1 AND id=$2 RETURNING id", uid, id, in.Name)
		}
	case strings.HasPrefix(path, "me/nutrition/"):
		if r.Method == "GET" {
			from, to := r.URL.Query().Get("from"), r.URL.Query().Get("to")
			a, e := time.Parse(time.DateOnly, from)
			b, f := time.Parse(time.DateOnly, to)
			if e != nil || f != nil || a.After(b) || b.Sub(a) > 365*24*time.Hour {
				return bad()
			}
			err = db.QueryRow(ctx, `SELECT json_build_object('entries',coalesce((SELECT json_agg(x ORDER BY day,id) FROM
 (SELECT id,day,name,quantity,unit,nutrients,source FROM nutrition_entries WHERE user_id=$1 AND day BETWEEN $2 AND $3)x),'[]'),
 'goals',coalesce((SELECT json_agg(y ORDER BY day DESC) FROM (SELECT day,nutrients FROM nutrition_goals WHERE user_id=$1 AND day<=$3)y),'[]'))`, uid, a, b).Scan(&data)
		} else if r.Method == "DELETE" {
			write("DELETE FROM nutrition_entries WHERE user_id=$1 AND id=$2 RETURNING id", uid, id)
		} else {
			date, e := time.Parse(time.DateOnly, in.Day)
			if e != nil || len(in.Nutrients) != 4 {
				return bad()
			}
			for i, v := range in.Nutrients {
				if v != nil && (*v < 0 || *v > 1e7) || r.Method == "PUT" && (v == nil && i > 0 || v != nil && *v == 0) {
					return bad()
				}
			}
			raw, _ := json.Marshal(in.Nutrients)
			if r.Method == "PUT" {
				_, err = db.Exec(ctx, "INSERT INTO nutrition_goals VALUES($1,$2,$3) ON CONFLICT(user_id,day) DO UPDATE SET nutrients=excluded.nutrients", uid, date, raw)
			} else {
				if !named || !positive || len(in.Source) > 300 || len(in.Unit) > 30 {
					return bad()
				}
				if r.Method == "POST" {
					write("INSERT INTO nutrition_entries(user_id,day,name,quantity,unit,nutrients,source) VALUES($1,$2,$3,$4,$5,$6,$7) RETURNING id", uid, date, in.Name, in.Quantity, in.Unit, raw, in.Source)
				} else {
					write("UPDATE nutrition_entries SET day=$2,name=$3,quantity=$4,unit=$5,nutrients=$6,source=$7 WHERE user_id=$1 AND id=$8 RETURNING id", uid, date, in.Name, in.Quantity, in.Unit, raw, in.Source, id)
				}
			}
		}
	default:
		return false
	}
	if errors.Is(err, pgx.ErrNoRows) {
		http.NotFound(w, r)
	} else if err != nil {
		http.Error(w, "Ошибка сохранения или чтения", 503)
	} else if data != nil {
		w.Header().Set("Content-Type", "application/json")
		w.Write(data)
	} else {
		w.WriteHeader(204)
	}
	return true
}
