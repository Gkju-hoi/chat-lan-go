package main

import (
	"database/sql"

	"github.com/Gkju-hoi/chat-lan-go/protocol"


	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func OpenStore(path string) (*Store, error) {

	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}




	db.SetMaxOpenConns(1)


	schema := `
	CREATE TABLE IF NOT EXISTS users (
		id         TEXT PRIMARY KEY,
		first_name TEXT NOT NULL,
		last_name  TEXT NOT NULL,
		online     INTEGER DEFAULT 0
	);
	CREATE TABLE IF NOT EXISTS messages (
		id       INTEGER PRIMARY KEY AUTOINCREMENT,
		from_id  TEXT NOT NULL,
		to_id    TEXT,               -- NULL для общего канала
		is_group INTEGER NOT NULL,   -- 1 = общий, 0 = личное
		text     TEXT NOT NULL,
		ts       TEXT NOT NULL
	);`
	if _, err := db.Exec(schema); err != nil {
		return nil, err
	}

	return &Store{db: db}, nil
}

func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (s *Store) SaveUser(id, first, last string) error {
	_, err := s.db.Exec(
		`INSERT INTO users (id, first_name, last_name, online) VALUES (?, ?, ?, 1)`,
		id, first, last,
	)
	return err
}

func (s *Store) SetOnline(id string, online bool) error {
	v := 0
	if online {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE users SET online = ? WHERE id = ?`, v, id)
	return err
}

func (s *Store) SaveMessage(from, to string, isGroup bool, text, ts string) error {

	var toVal interface{}
	if to != "" {
		toVal = to
	}
	ig := 0
	if isGroup {
		ig = 1
	}
	_, err := s.db.Exec(
		`INSERT INTO messages (from_id, to_id, is_group, text, ts) VALUES (?, ?, ?, ?, ?)`,
		from, toVal, ig, text, ts,
	)
	return err
}

func (s *Store) GroupHistory() ([]protocol.Message, error) {
	rows, err := s.db.Query(`
		SELECT m.from_id, u.first_name, m.text, m.ts
		FROM messages m
		JOIN users u ON u.id = m.from_id
		WHERE m.is_group = 1
		ORDER BY m.ts, m.id`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []protocol.Message
	for rows.Next() {
		var from, name, text, ts string
		if err := rows.Scan(&from, &name, &text, &ts); err != nil {
			return nil, err
		}
		out = append(out, protocol.Message{
			Type:     protocol.TypeGroupMsg,
			From:     from,
			FromName: name,
			Text:     text,
			Ts:       ts,
		})
	}
	return out, rows.Err()
}

func (s *Store) PrivateHistory(a, b string) ([]protocol.Message, error) {
	rows, err := s.db.Query(`
		SELECT m.from_id, u.first_name, m.to_id, m.text, m.ts
		FROM messages m
		JOIN users u ON u.id = m.from_id
		WHERE m.is_group = 0
		  AND ((m.from_id = ? AND m.to_id = ?) OR (m.from_id = ? AND m.to_id = ?))
		ORDER BY m.ts, m.id`,
		a, b, b, a)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []protocol.Message
	for rows.Next() {
		var from, name, text, ts string
		var to sql.NullString
		if err := rows.Scan(&from, &name, &to, &text, &ts); err != nil {
			return nil, err
		}
		out = append(out, protocol.Message{
			Type:     protocol.TypePrivateMsg,
			From:     from,
			FromName: name,
			To:       to.String,
			Text:     text,
			Ts:       ts,
		})
	}
	return out, rows.Err()
}
