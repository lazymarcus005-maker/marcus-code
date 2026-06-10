package trace

import (
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

type Session struct {
	ID        string
	Provider  string
	Prompt    string
	CreatedAt time.Time
}

type Event struct {
	Timestamp     time.Time
	Type          string
	Provider      string
	Model         string
	ResultSummary string
	Error         string
}

func NewStore(path string) (*Store, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return nil, err
	}
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}
	store := &Store{db: db}
	if err := store.migrate(); err != nil {
		db.Close()
		return nil, err
	}
	if err := store.configure(); err != nil {
		db.Close()
		return nil, err
	}
	return store, nil
}

func (s *Store) Close() error {
	if s == nil || s.db == nil {
		return nil
	}
	return s.db.Close()
}

func (s *Store) migrate() error {
	statements := []string{
		`create table if not exists sessions (
			id text primary key,
			provider text not null,
			prompt text not null,
			created_at text not null
		);`,
		`create table if not exists events (
			id integer primary key autoincrement,
			session_id text not null,
			timestamp text not null,
			type text not null,
			provider text,
			model text,
			result_summary text,
			error text,
			foreign key(session_id) references sessions(id)
		);`,
	}
	for _, stmt := range statements {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}
	return nil
}

func (s *Store) configure() error {
	requiredStatements := []string{
		`pragma busy_timeout = 5000;`,
		`pragma foreign_keys = ON;`,
	}
	for _, stmt := range requiredStatements {
		if _, err := s.db.Exec(stmt); err != nil {
			return err
		}
	}

	optionalStatements := []string{
		`pragma journal_mode = WAL;`,
		`pragma synchronous = NORMAL;`,
	}
	for _, stmt := range optionalStatements {
		if _, err := s.db.Exec(stmt); err != nil {
			continue
		}
	}
	return nil
}

func (s *Store) CreateSession(provider, prompt string) (string, error) {
	id := fmt.Sprintf("%d", time.Now().UnixNano())
	now := time.Now().UTC()
	_, err := s.db.Exec(`insert into sessions(id, provider, prompt, created_at) values(?, ?, ?, ?)`, id, provider, prompt, now.Format(time.RFC3339Nano))
	return id, err
}

func (s *Store) AppendEvent(sessionID string, event Event) error {
	if event.Timestamp.IsZero() {
		event.Timestamp = time.Now().UTC()
	}
	_, err := s.db.Exec(
		`insert into events(session_id, timestamp, type, provider, model, result_summary, error) values(?, ?, ?, ?, ?, ?, ?)`,
		sessionID,
		event.Timestamp.Format(time.RFC3339Nano),
		event.Type,
		event.Provider,
		event.Model,
		event.ResultSummary,
		event.Error,
	)
	return err
}

func (s *Store) LatestSessionID() (string, error) {
	var id string
	err := s.db.QueryRow(`select id from sessions order by created_at desc limit 1`).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", fmt.Errorf("no sessions found")
	}
	return id, err
}

func (s *Store) LoadSession(sessionID string) (*Session, []Event, error) {
	var createdAt string
	session := &Session{}
	err := s.db.QueryRow(`select id, provider, prompt, created_at from sessions where id = ?`, sessionID).Scan(&session.ID, &session.Provider, &session.Prompt, &createdAt)
	if err != nil {
		return nil, nil, err
	}
	session.CreatedAt, _ = time.Parse(time.RFC3339Nano, createdAt)

	rows, err := s.db.Query(`select timestamp, type, provider, model, result_summary, error from events where session_id = ? order by id asc`, sessionID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	var events []Event
	for rows.Next() {
		var evt Event
		var ts string
		if err := rows.Scan(&ts, &evt.Type, &evt.Provider, &evt.Model, &evt.ResultSummary, &evt.Error); err != nil {
			return nil, nil, err
		}
		evt.Timestamp, _ = time.Parse(time.RFC3339Nano, ts)
		events = append(events, evt)
	}
	return session, events, rows.Err()
}
