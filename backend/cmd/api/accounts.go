package main

import (
	"crypto/pbkdf2"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/json"
	"errors"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"io"
	"net/http"
	"net/mail"
	"os"
	"slices"
	"strconv"
	"strings"
	"time"
	_ "time/tzdata"
)

type input struct {
	Token                           string
	Day, Amount, Source, Suggestion string
	Checked                         bool
	Nutrients                       []*float64

	Equipment                       []string
	Custom, Unit                    string
	Email, Password, Name, Timezone string
	Ingredient                      int64
	Quantity                        *float64
	Approximate                     bool
	Expires                         *string
}

func derive(password, salt string) []byte {
	b, err := pbkdf2.Key(sha256.New, password, []byte(salt), 600000, 32)
	if err != nil {
		panic(err)
	}
	return b
}
func accounts(router chi.Router, db *pgxpool.Pool) {
	router.Route("/api/v1", func(r chi.Router) {
		r.Use(func(next http.Handler) http.Handler {
			return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Cache-Control", "no-store")
				if r.Method != "GET" && r.Header.Get("X-FoodRadar") != "1" {
					http.Error(w, "Запрос отклонён", 403)
					return
				}
				next.ServeHTTP(w, r)
			})
		})
		registerRecipes(r)
		handle := func(w http.ResponseWriter, r *http.Request) {
			ctx := r.Context()
			path := r.URL.Path
			fail := func() { http.Error(w, "Сервис временно недоступен", 503) }
			bad := func() { http.Error(w, "Проверьте введённые данные", 422) }
			var in input
			if r.Method != "GET" && r.Method != "DELETE" && path != "/api/v1/auth/logout" {
				d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8192))
				d.DisallowUnknownFields()
				if d.Decode(&in) != nil || d.Decode(&struct{}{}) != io.EOF {
					bad()
					return
				}
			}
			in.Name = strings.TrimSpace(in.Name)
			validProfile := func() bool {
				_, err := time.LoadLocation(in.Timezone)
				return err == nil && in.Timezone != "" && in.Timezone != "Local" && in.Name != "" && len([]rune(in.Name)) <= 60
			}
			if mailAction(w, r, db, in) {
				return
			}
			var uid int64
			cookie := func(token string, age int) {
				http.SetCookie(w, &http.Cookie{Name: "fr_session", Value: token, Path: "/", MaxAge: age, HttpOnly: true, Secure: os.Getenv("COOKIE_SECURE") == "true", SameSite: http.SameSiteLaxMode})
			}
			if path == "/api/v1/auth/register" || path == "/api/v1/auth/login" {
				email := strings.ToLower(strings.TrimSpace(in.Email))
				addr, err := mail.ParseAddress(email)
				if err != nil || addr.Address != email || len(email) > 254 || len([]rune(in.Password)) < 10 || len(in.Password) > 512 {
					bad()
					return
				}
				salt := rand.Text()
				var hash []byte
				var verified bool
				if path == "/api/v1/auth/register" {
					if !validProfile() {
						bad()
						return
					}
					err = db.QueryRow(ctx, "INSERT INTO users(email,name,timezone,salt,password_hash) VALUES($1,$2,$3,$4,$5) ON CONFLICT DO NOTHING RETURNING id", email, in.Name, in.Timezone, salt, derive(in.Password, salt)).Scan(&uid)
					if errors.Is(err, pgx.ErrNoRows) {
						http.Error(w, "Эта почта уже зарегистрирована", 409)
						return
					}
				} else {
					err = db.QueryRow(ctx, "SELECT id,salt,password_hash,verified_at IS NOT NULL FROM users WHERE email=$1", email).Scan(&uid, &salt, &hash, &verified)
					match := subtle.ConstantTimeCompare(derive(in.Password, salt), hash)
					if errors.Is(err, pgx.ErrNoRows) || err == nil && match != 1 {
						http.Error(w, "Неверная почта или пароль", 401)
						return
					}
				}
				if err != nil {
					fail()
					return
				}
				if path == "/api/v1/auth/register" {
					if e := issue(ctx, db, email, "verify"); e != nil {
						http.Error(w, "Аккаунт создан. Не удалось отправить письмо. Запросите новое подтверждение.", 503)
						return
					}
					w.WriteHeader(204)
					return
				}
				if !verified {
					http.Error(w, "Подтвердите почту. При необходимости запросите новое письмо.", 403)
					return
				}
				token := rand.Text()
				key := sha256.Sum256([]byte(token))
				err = db.QueryRow(ctx, "WITH cleanup AS (DELETE FROM sessions WHERE user_id=$2 AND expires_at<=now()) INSERT INTO sessions SELECT $1,id,now()+interval '7 days' FROM users WHERE id=$2 AND password_hash=$3 FOR UPDATE RETURNING user_id", key[:], uid, hash).Scan(&uid)
				if err != nil {
					fail()
					return
				}
				cookie(token, 604800)
				w.WriteHeader(204)
				return
			}
			c, err := r.Cookie("fr_session")
			if err != nil {
				http.Error(w, "Войдите в аккаунт", 401)
				return
			}
			key := sha256.Sum256([]byte(c.Value))
			err = db.QueryRow(ctx, "SELECT user_id FROM sessions JOIN users ON users.id=user_id WHERE digest=$1 AND expires_at>now() AND verified_at IS NOT NULL", key[:]).Scan(&uid)
			if errors.Is(err, pgx.ErrNoRows) {
				http.Error(w, "Войдите в аккаунт", 401)
				return
			}
			if err != nil {
				fail()
				return
			}
			if planner(w, r, db, uid, in) {
				return
			}
			var data []byte
			switch {
			case path == "/api/v1/auth/logout":
				_, err = db.Exec(ctx, "DELETE FROM sessions WHERE digest=$1", key[:])
				cookie("", -1)
			case path == "/api/v1/me":
				if r.Method == "DELETE" {
					_, err = db.Exec(ctx, "DELETE FROM users WHERE id=$1", uid)
					cookie("", -1)
					break
				}
				err = db.QueryRow(ctx, "SELECT row_to_json(p) FROM (SELECT email,name,timezone,equipment,verified_at FROM users WHERE id=$1)p", uid).Scan(&data)
			case path == "/api/v1/me/equipment":
				if in.Equipment == nil || len(in.Equipment) > len(devices) {
					bad()
					return
				}
				for _, v := range in.Equipment {
					if !slices.Contains(devices, v) {
						bad()
						return
					}
				}
				_, err = db.Exec(ctx, "UPDATE users SET equipment=$2 WHERE id=$1", uid, in.Equipment)
			case path == "/api/v1/me/preferences":
				if !validProfile() {
					bad()
					return
				}
				_, err = db.Exec(ctx, "UPDATE users SET name=$2,timezone=$3 WHERE id=$1", uid, in.Name, in.Timezone)
			case path == "/api/v1/me/pantry":
				err = db.QueryRow(ctx, `SELECT coalesce(json_agg(p),'[]') FROM (
 SELECT l.id,coalesce(ingredient_id,0) AS ingredient,coalesce(custom_name,i.name) AS name,coalesce(i.unit,custom_unit) AS unit,i.name AS canonical,custom_name AS custom,quantity,approximate,expires_on AS expires,
 expires_on-(now() AT TIME ZONE u.timezone)::date AS days
 FROM pantry_lots l JOIN users u ON u.id=l.user_id LEFT JOIN ingredients i ON i.id=l.ingredient_id
 WHERE l.user_id=$1 ORDER BY expires_on,l.id)p`, uid).Scan(&data)
			default:
				id, _ := strconv.ParseInt(chi.URLParam(r, "id"), 10, 64)
				if r.Method == "DELETE" {
					err = db.QueryRow(ctx, "DELETE FROM pantry_lots WHERE user_id=$1 AND id=$2 RETURNING id", uid, id).Scan(&id)
				} else {
					if in.Expires != nil {
						if _, e := time.Parse("2006-01-02", *in.Expires); e != nil {
							bad()
							return
						}
					}
					if in.Quantity == nil && in.Approximate || in.Quantity != nil && (*in.Quantity <= 0 || *in.Quantity > 1e9) {
						bad()
						return
					}
					sql := "INSERT INTO pantry_lots(user_id,ingredient_id,quantity,approximate,expires_on) SELECT $1,id,$3,$4,$5::text::date FROM ingredients WHERE id=$2 RETURNING id"
					args := []any{uid, in.Ingredient, in.Quantity, in.Approximate, in.Expires}
					if r.Method == "POST" && in.Custom != "" {
						name := strings.TrimSpace(in.Custom)
						if name == "" || len([]rune(name)) > 100 || !slices.Contains([]string{"г", "мл", "шт."}, in.Unit) {
							bad()
							return
						}
						sql = "INSERT INTO pantry_lots(user_id,ingredient_id,quantity,approximate,expires_on,custom_name,custom_unit) SELECT $1,i.id,$3,$4,$5::text::date,$6,$7 FROM (VALUES(1)) AS x(n) LEFT JOIN ingredients i ON i.id=$2 WHERE $2=0 OR i.unit=$7 RETURNING id"
						args = append(args, name, in.Unit)
					}
					if r.Method == "PATCH" {
						sql = "UPDATE pantry_lots SET quantity=$3,approximate=$4,expires_on=$5::text::date WHERE user_id=$1 AND id=$2 RETURNING id"
						args[1] = id
					}
					err = db.QueryRow(ctx, sql, args...).Scan(&id)
				}
			}
			if errors.Is(err, pgx.ErrNoRows) {
				http.NotFound(w, r)
				return
			}
			if err != nil {
				fail()
				return
			}
			if data != nil {
				w.Header().Set("Content-Type", "application/json")
				w.Write(data)
				return
			}
			w.WriteHeader(204)
		}
		for _, action := range []string{"register", "login", "logout", "verify", "resend", "forgot", "reset"} {
			r.Post("/auth/"+action, handle)
		}
		r.Put("/me/equipment", handle)
		for _, path := range []string{"/me/shopping-lists", "/me/nutrition/entries"} {
			r.Get(path, handle)
			r.Post(path, handle)
			r.Patch(path+"/{id}", handle)
			r.Delete(path+"/{id}", handle)
		}
		r.Post("/me/shopping-lists/{id}/items", handle)
		r.Patch("/me/shopping-items/{id}", handle)
		r.Delete("/me/shopping-items/{id}", handle)
		r.Put("/me/minimums", handle)
		r.Put("/me/nutrition/goals", handle)
		r.Get("/products/barcode/{code}", handle)
		r.Get("/me", handle)
		r.Delete("/me", handle)
		r.Patch("/me/preferences", handle)
		r.Get("/me/pantry", handle)
		r.Post("/me/pantry/lots", handle)
		r.Patch("/me/pantry/lots/{id}", handle)
		r.Delete("/me/pantry/lots/{id}", handle)
	})
}
