package main

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"errors"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"log"
	"mime"
	"net"
	"net/http"
	"net/mail"
	"net/smtp"
	"net/url"
	"os"
	"strings"
	"time"
)

func delivery(to, purpose, token string) error {
	addr, from, root := os.Getenv("SMTP_ADDR"), os.Getenv("SMTP_FROM"), os.Getenv("APP_URL")
	production := os.Getenv("COOKIE_SECURE") == "true"
	if !production {
		if addr == "" {
			addr = "127.0.0.1:1025"
		}
		if from == "" {
			from = "noreply@foodradar.test"
		}
		if root == "" {
			root = "http://127.0.0.1:3200"
		}
	}
	host, _, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	u, err := url.Parse(root)
	if err != nil || u.Host == "" || u.User != nil || production && u.Scheme != "https" {
		return errors.New("invalid APP_URL")
	}
	sender, err := mail.ParseAddress(from)
	if err != nil || sender.Address != from {
		return errors.New("invalid sender")
	}
	conn, err := net.DialTimeout("tcp", addr, 3*time.Second)
	if err != nil {
		return err
	}
	defer conn.Close()
	conn.SetDeadline(time.Now().Add(5 * time.Second))
	client, err := smtp.NewClient(conn, host)
	if err != nil {
		return err
	}
	defer client.Close()
	if production || os.Getenv("SMTP_USER") != "" || host != "mailpit" && host != "127.0.0.1" && host != "localhost" {
		if err = client.StartTLS(&tls.Config{ServerName: host, MinVersion: tls.VersionTLS12}); err != nil {
			return err
		}
		if err = client.Auth(smtp.PlainAuth("", os.Getenv("SMTP_USER"), os.Getenv("SMTP_PASSWORD"), host)); err != nil {
			return err
		}
	}
	if err = client.Mail(from); err != nil {
		return err
	}
	if err = client.Rcpt(to); err != nil {
		return err
	}
	body, err := client.Data()
	if err != nil {
		return err
	}
	title, ttl := "Подтвердите почту FoodRadar", "24 часа"
	if purpose == "reset" {
		title, ttl = "Смена пароля FoodRadar", "30 минут"
	}
	link := strings.TrimRight(root, "/") + "/#" + purpose + "=" + token
	_, err = fmt.Fprintf(body, "From: FoodRadar <%s>\r\nTo: %s\r\nSubject: %s\r\nMIME-Version: 1.0\r\nContent-Type: text/plain; charset=UTF-8\r\nContent-Transfer-Encoding: 8bit\r\n\r\n%s\r\n\r\n%s\r\n\r\nСсылка действует %s. Если вы не запрашивали письмо, проигнорируйте его.\r\n", from, to, mime.BEncoding.Encode("UTF-8", title), title, link, ttl)
	if err != nil {
		return err
	}
	return body.Close()
}

func issue(ctx context.Context, db *pgxpool.Pool, email, purpose string) error {
	token := rand.Text()
	digest := sha256.Sum256([]byte(token))
	tag, err := db.Exec(ctx, `INSERT INTO email_tokens(user_id,purpose,digest,expires_at)
 SELECT id,$2,$3,now()+CASE WHEN $2='reset' THEN interval '30 minutes' ELSE interval '24 hours' END
 FROM users WHERE email=$1 AND ($2='reset' OR verified_at IS NULL)
 ON CONFLICT(user_id,purpose) DO UPDATE SET digest=excluded.digest,created_at=now(),expires_at=excluded.expires_at
 WHERE email_tokens.created_at<now()-interval '60 seconds'`, email, purpose, digest[:])
	if err != nil || tag.RowsAffected() == 0 {
		return err
	}
	if err = delivery(email, purpose, token); err != nil {
		db.Exec(ctx, "DELETE FROM email_tokens WHERE digest=$1", digest[:])
		return err
	}
	return nil
}

var sends = make(chan struct{}, 8)

func mailAction(w http.ResponseWriter, r *http.Request, db *pgxpool.Pool, in input) bool {
	action := strings.TrimPrefix(r.URL.Path, "/api/v1/auth/")
	switch action {
	case "forgot", "resend":
		email := strings.ToLower(strings.TrimSpace(in.Email))
		purpose := "verify"
		if action == "forgot" {
			purpose = "reset"
		}
		// Identical response and asynchronous delivery for registered and unknown addresses.
		select {
		case sends <- struct{}{}:
			go func() {
				defer func() { <-sends }()
				ctx, cancel := context.WithTimeout(context.Background(), 12*time.Second)
				defer cancel()
				if issue(ctx, db, email, purpose) != nil {
					log.Print("mail delivery failed")
				}
			}()
		default:
			http.Error(w, "Повторите позже", 503)
			return true
		}
		w.WriteHeader(204)
		return true
	case "verify", "reset":
	default:
		return false
	}
	invalid := func() {
		http.Error(w, "Ссылка недействительна или истекла. Запросите новое письмо.", 422)
	}
	if len(in.Token) < 20 || len(in.Token) > 100 {
		invalid()
		return true
	}
	if action == "reset" && (len([]rune(in.Password)) < 10 || len(in.Password) > 512) {
		http.Error(w, "Используйте пароль от 10 символов", 422)
		return true
	}
	ctx := r.Context()
	digest := sha256.Sum256([]byte(in.Token))
	err := pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		var uid int64
		e := tx.QueryRow(ctx, `SELECT u.id FROM users u JOIN email_tokens t ON t.user_id=u.id
 WHERE t.digest=$1 AND t.purpose=$2 AND t.expires_at>now() FOR UPDATE OF u`, digest[:], action).Scan(&uid)
		if e != nil {
			return e
		}
		tag, e := tx.Exec(ctx, "DELETE FROM email_tokens WHERE digest=$1 AND expires_at>clock_timestamp()", digest[:])
		if e != nil {
			return e
		}
		if tag.RowsAffected() != 1 {
			return pgx.ErrNoRows
		}
		if action == "reset" {
			salt := rand.Text()
			if _, e = tx.Exec(ctx, "UPDATE users SET salt=$2,password_hash=$3 WHERE id=$1", uid, salt, derive(in.Password, salt)); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, "DELETE FROM sessions WHERE user_id=$1", uid); e != nil {
				return e
			}
			if _, e = tx.Exec(ctx, "DELETE FROM email_tokens WHERE user_id=$1", uid); e != nil {
				return e
			}
		}
		_, e = tx.Exec(ctx, "UPDATE users SET verified_at=coalesce(verified_at,now()) WHERE id=$1", uid)
		return e
	})
	if errors.Is(err, pgx.ErrNoRows) {
		invalid()
	} else if err != nil {
		http.Error(w, "Повторите позже", 503)
	} else {
		w.WriteHeader(204)
	}
	return true
}
