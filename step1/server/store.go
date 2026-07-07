package main

// store.go — подключение к SQLite и создание таблиц при старте сервера.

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
	// Драйвер называется "sqlite" (из modernc.org/sqlite).
	db, err := sql.Open("sqlite", path)
	if err != nil {
		return nil, err
	}

	// SQLite не любит одновременную запись — ограничиваем пул одним соединением.
	db.SetMaxOpenConns(1)

	// Две таблицы: пользователи и сообщения. Заготовки на будущее — заполнять начнём позже.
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
