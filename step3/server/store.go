package main

// store.go — подключение к SQLite и работа с таблицей пользователей.
// На этом этапе добавляем сохранение пользователей и смену их статуса online.

import (
	"database/sql"

	// Пустой импорт регистрирует драйвер "sqlite" (чистый Go, без Си-компилятора).
	_ "modernc.org/sqlite"
)

// Store — обёртка над подключением к базе.
type Store struct {
	db *sql.DB
}

// OpenStore открывает файл базы chat.db и создаёт таблицы, если их ещё нет.
func OpenStore(path string) (*Store, error) {
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// SQLite не любит одновременную запись — ограничиваем пул одним соединением.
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

// CountUsers возвращает, сколько пользователей уже в базе.
// Нужно, чтобы при старте продолжить нумерацию id (u1, u2, ...) без коллизий.
func (s *Store) CountUsers() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

// SaveUser сохраняет нового пользователя и сразу помечает его онлайн (online = 1).
func (s *Store) SaveUser(id, first, last string) error {
	_, err := s.db.Exec(
		`INSERT INTO users (id, first_name, last_name, online) VALUES (?, ?, ?, 1)`,
		id, first, last,
	)
	return err
}

// SetOnline меняет статус пользователя: онлайн (true) или офлайн (false).
func (s *Store) SetOnline(id string, online bool) error {
	v := 0
	if online {
		v = 1
	}
	_, err := s.db.Exec(`UPDATE users SET online = ? WHERE id = ?`, v, id)
	return err
}
