package gallery

import (
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"time"

	"github.com/jmoiron/monet/db"
	"github.com/jmoiron/sqlx"
)

// An APIToken is what is known of the token of the classification API. The token
// itself is shown when it is made, and not kept.
type APIToken struct {
	CreatedAt int64 `db:"created_at"`
	UsedAt    int64 `db:"used_at"`
}

// Created is when it was made.
func (t APIToken) Created() string { return fmtTime(time.Unix(t.CreatedAt, 0), "Jan 2, 2006 15:04") }

// Used is when it last let someone in; blank if it never has.
func (t APIToken) Used() string {
	if t.UsedAt == 0 {
		return ""
	}
	return fmtTime(time.Unix(t.UsedAt, 0), "Jan 2, 2006 15:04")
}

// TokenService keeps the token of the API. There is one at a time.
type TokenService struct{ db db.DB }

func NewTokenService(d db.DB) *TokenService { return &TokenService{db: d} }

func hashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

// New makes a token, in place of any there was.
func (s *TokenService) New() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	token := base64.RawURLEncoding.EncodeToString(b)
	err := db.With(s.db, func(tx *sqlx.Tx) error {
		if _, err := tx.Exec(`DELETE FROM api_token`); err != nil {
			return err
		}
		_, err := tx.Exec(`INSERT INTO api_token (hash) VALUES (?)`, hashToken(token))
		return err
	})
	if err != nil {
		return "", err
	}
	return token, nil
}

// Revoke leaves no token.
func (s *TokenService) Revoke() error {
	_, err := s.db.Exec(`DELETE FROM api_token`)
	return err
}

// Current is the token there is; nil if there is none.
func (s *TokenService) Current() (*APIToken, error) {
	var t APIToken
	err := s.db.Get(&t, `SELECT created_at, used_at FROM api_token LIMIT 1`)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &t, nil
}

// Check says if token is the token, and notes that it was used.
func (s *TokenService) Check(token string) (bool, error) {
	if token == "" {
		return false, nil
	}
	res, err := s.db.Exec(`UPDATE api_token SET used_at=strftime('%s', 'now') WHERE hash=?`, hashToken(token))
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}
