package main

import (
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"time"

	_ "modernc.org/sqlite"
)

const tombstoneLifetime = 30 * 24 * time.Hour

var errPasteNotFound = errors.New("paste not found")
var errPasteGone = errors.New("paste is no longer available")

type store struct {
	db *sql.DB
}

type pasteView struct {
	ID        string
	Body      string
	State     string
	Reason    string
	Burn      bool
	TTL       time.Duration
	ExpiresAt time.Time
}

func openStore(path string) (*store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(1)
	if _, err := db.Exec(`PRAGMA journal_mode = WAL; PRAGMA busy_timeout = 5000;`); err != nil {
		db.Close()
		return nil, fmt.Errorf("configure database: %w", err)
	}
	const schema = `
CREATE TABLE IF NOT EXISTS pastes (
	id TEXT PRIMARY KEY,
	body TEXT NOT NULL,
	ttl_seconds INTEGER NOT NULL,
	burn_after_read INTEGER NOT NULL DEFAULT 0,
	state TEXT NOT NULL DEFAULT 'live' CHECK (state IN ('live', 'watched', 'expired', 'burnt')),
	created_at INTEGER NOT NULL,
	last_read_at INTEGER,
	expires_at INTEGER NOT NULL,
	deleted_at INTEGER
);
CREATE INDEX IF NOT EXISTS pastes_expiry ON pastes(state, expires_at);
CREATE INDEX IF NOT EXISTS pastes_tombstones ON pastes(state, deleted_at);
`
	if _, err := db.Exec(schema); err != nil {
		db.Close()
		return nil, fmt.Errorf("initialize database: %w", err)
	}
	return &store{db: db}, nil
}

func (s *store) close() error {
	return s.db.Close()
}

func (s *store) create(body string, ttl time.Duration, burn bool) (string, error) {
	var bytes [12]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", fmt.Errorf("generate paste id: %w", err)
	}
	id := base64.RawURLEncoding.EncodeToString(bytes[:])
	now := time.Now().UTC()
	burnValue := 0
	if burn {
		burnValue = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO pastes (id, body, ttl_seconds, burn_after_read, created_at, expires_at)
		 VALUES (?, ?, ?, ?, ?, ?)`,
		id, body, int64(ttl/time.Second), burnValue,
		now.UnixMilli(), now.Add(ttl).UnixMilli(),
	)
	if err != nil {
		return "", fmt.Errorf("save paste: %w", err)
	}
	return id, nil
}

func (s *store) link(id string) (pasteView, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return pasteView{}, fmt.Errorf("begin paste link lookup: %w", err)
	}
	defer tx.Rollback()

	var view pasteView
	var ttlSeconds int64
	var burn int
	var expiresAt int64
	err = tx.QueryRow(
		`SELECT state, ttl_seconds, burn_after_read, expires_at
		 FROM pastes WHERE id = ?`, id,
	).Scan(&view.State, &ttlSeconds, &burn, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return pasteView{}, errPasteNotFound
	}
	if err != nil {
		return pasteView{}, fmt.Errorf("read paste link: %w", err)
	}
	view.ID = id
	view.TTL = time.Duration(ttlSeconds) * time.Second
	view.Burn = burn != 0
	view.ExpiresAt = time.UnixMilli(expiresAt).UTC()

	if view.State == "expired" {
		view.Reason = "it sat unread for its whole window, so the body was wiped. this stub — the page you're reading — is kept for 30 days so the death stays explainable, then deleted too."
		return view, tx.Commit()
	}
	if view.State == "burnt" {
		view.Reason = "burned after its first read — the body was wiped at that moment, not merely hidden. this stub is kept for 30 days so the death stays explainable, then deleted too."
		return view, tx.Commit()
	}
	now := time.Now().UTC()
	if !view.ExpiresAt.After(now) {
		if _, err := tx.Exec(
			`UPDATE pastes SET body = '', state = 'expired', deleted_at = ? WHERE id = ?`,
			now.UnixMilli(), id,
		); err != nil {
			return pasteView{}, fmt.Errorf("expire paste link: %w", err)
		}
		view.State = "expired"
		view.Reason = "it sat unread for its whole window, so the body was wiped. this stub — the page you're reading — is kept for 30 days so the death stays explainable, then deleted too."
		view.Body = ""
		if err := tx.Commit(); err != nil {
			return pasteView{}, fmt.Errorf("commit expired paste link: %w", err)
		}
		return view, nil
	}
	if err := tx.Commit(); err != nil {
		return pasteView{}, fmt.Errorf("commit paste link lookup: %w", err)
	}
	return view, nil
}

func (s *store) open(id string) (pasteView, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return pasteView{}, fmt.Errorf("begin paste read: %w", err)
	}
	defer tx.Rollback()

	var view pasteView
	var ttlSeconds int64
	var burn int
	var expiresAt int64
	err = tx.QueryRow(
		`SELECT body, state, ttl_seconds, burn_after_read, expires_at
		 FROM pastes WHERE id = ?`, id,
	).Scan(&view.Body, &view.State, &ttlSeconds, &burn, &expiresAt)
	if errors.Is(err, sql.ErrNoRows) {
		return pasteView{}, errPasteNotFound
	}
	if err != nil {
		return pasteView{}, fmt.Errorf("read paste: %w", err)
	}
	view.ID = id
	view.TTL = time.Duration(ttlSeconds) * time.Second
	view.ExpiresAt = time.UnixMilli(expiresAt).UTC()
	view.Burn = burn != 0

	if view.State == "expired" {
		view.Reason = "it sat unread for its whole window, so the body was wiped. this stub — the page you're reading — is kept for 30 days so the death stays explainable, then deleted too."
		return view, tx.Commit()
	}
	if view.State == "burnt" {
		view.Reason = "burned after its first read — the body was wiped at that moment, not merely hidden. this stub is kept for 30 days so the death stays explainable, then deleted too."
		return view, tx.Commit()
	}

	now := time.Now().UTC()
	if !view.ExpiresAt.After(now) {
		if _, err := tx.Exec(
			`UPDATE pastes SET body = '', state = 'expired', deleted_at = ? WHERE id = ?`,
			now.UnixMilli(), id,
		); err != nil {
			return pasteView{}, fmt.Errorf("expire paste: %w", err)
		}
		if err := tx.Commit(); err != nil {
			return pasteView{}, fmt.Errorf("commit expired paste: %w", err)
		}
		view.State = "expired"
		view.Reason = "it sat unread for its whole window, so the body was wiped. this stub — the page you're reading — is kept for 30 days so the death stays explainable, then deleted too."
		view.Body = ""
		return view, nil
	}

	nextExpiry := now.Add(view.TTL).UnixMilli()
	if view.Burn {
		if _, err := tx.Exec(
			`UPDATE pastes SET body = '', state = 'burnt', last_read_at = ?, deleted_at = ? WHERE id = ?`,
			now.UnixMilli(), now.UnixMilli(), id,
		); err != nil {
			return pasteView{}, fmt.Errorf("burn paste: %w", err)
		}
		view.State = "live"
	} else {
		if _, err := tx.Exec(
			`UPDATE pastes SET state = 'watched', last_read_at = ?, expires_at = ? WHERE id = ?`,
			now.UnixMilli(), nextExpiry, id,
		); err != nil {
			return pasteView{}, fmt.Errorf("mark paste as watched: %w", err)
		}
		view.State = "watched"
		view.ExpiresAt = time.UnixMilli(nextExpiry).UTC()
	}
	if err := tx.Commit(); err != nil {
		return pasteView{}, fmt.Errorf("commit paste read: %w", err)
	}
	return view, nil
}

func (s *store) heartbeat(id string) (time.Time, error) {
	now := time.Now().UTC()
	result, err := s.db.Exec(
		`UPDATE pastes SET state = 'watched', last_read_at = ?,
		 expires_at = ? + ttl_seconds * 1000
		 WHERE id = ? AND state IN ('live', 'watched') AND burn_after_read = 0 AND expires_at > ?`,
		now.UnixMilli(), now.UnixMilli(), id, now.UnixMilli(),
	)
	if err != nil {
		return time.Time{}, fmt.Errorf("refresh paste expiry: %w", err)
	}
	updated, err := result.RowsAffected()
	if err != nil {
		return time.Time{}, fmt.Errorf("check paste refresh: %w", err)
	}
	if updated == 0 {
		var state string
		var expiresAt int64
		var burn int
		if err := s.db.QueryRow(
			`SELECT state, expires_at, burn_after_read FROM pastes WHERE id = ?`, id,
		).Scan(&state, &expiresAt, &burn); errors.Is(err, sql.ErrNoRows) {
			return time.Time{}, errPasteNotFound
		} else if err != nil {
			return time.Time{}, fmt.Errorf("check paste state: %w", err)
		}
		if state == "live" || state == "watched" {
			if burn != 0 {
				return time.Time{}, errPasteGone
			}
			if expiresAt <= now.UnixMilli() {
				if _, err := s.db.Exec(
					`UPDATE pastes SET body = '', state = 'expired', deleted_at = ? WHERE id = ?`,
					now.UnixMilli(), id,
				); err != nil {
					return time.Time{}, fmt.Errorf("expire idle paste: %w", err)
				}
			}
			return time.Time{}, errPasteGone
		}
		return time.Time{}, errPasteGone
	}
	var expiresAt int64
	if err := s.db.QueryRow(`SELECT expires_at FROM pastes WHERE id = ?`, id).Scan(&expiresAt); err != nil {
		return time.Time{}, fmt.Errorf("read refreshed paste expiry: %w", err)
	}
	return time.UnixMilli(expiresAt).UTC(), nil
}

func (s *store) expire() error {
	now := time.Now().UTC()
	if _, err := s.db.Exec(
		`UPDATE pastes SET body = '', state = 'expired', deleted_at = ?
		 WHERE state IN ('live', 'watched') AND expires_at <= ?`,
		now.UnixMilli(), now.UnixMilli(),
	); err != nil {
		return fmt.Errorf("expire idle pastes: %w", err)
	}
	if _, err := s.db.Exec(
		`DELETE FROM pastes WHERE state IN ('expired', 'burnt') AND deleted_at < ?`,
		now.Add(-tombstoneLifetime).UnixMilli(),
	); err != nil {
		return fmt.Errorf("prune old tombstones: %w", err)
	}
	return nil
}

func (s *store) sweep() {
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for range ticker.C {
		if err := s.expire(); err != nil {
			log.Printf("idle paste sweep: %v", err)
		}
	}
}
