package main

import (
	"database/sql"
	"log"

	_ "modernc.org/sqlite"
)

var db *sql.DB

func initDB() {
	var err error
	db, err = sql.Open("sqlite", "./users.db")
	if err != nil {
		log.Fatal("Erro ao abrir banco:", err)
	}

	// Cria a tabela se não existir
	_, err = db.Exec(`
        CREATE TABLE IF NOT EXISTS users (
            id        TEXT PRIMARY KEY,
            first_name TEXT NOT NULL,
            last_name  TEXT NOT NULL,
            biography  TEXT NOT NULL
        );
    `)
	if err != nil {
		log.Fatal("Erro ao criar tabela:", err)
	}
}

// Busca todos os usuários
func getAllUsers() ([]User, error) {
	rows, err := db.Query("SELECT id, first_name, last_name, biography FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		err := rows.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Biography)
		if err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

// Busca um usuário por ID
func getUserByID(id string) (User, error) {
	var u User
	// Placeholder ? evita SQL Injection
	row := db.QueryRow(
		"SELECT id, first_name, last_name, biography FROM users WHERE id = ?", id,
	)
	err := row.Scan(&u.ID, &u.FirstName, &u.LastName, &u.Biography)
	return u, err
}

// Cria um usuário
func createUser(u User) error {
	_, err := db.Exec(
		"INSERT INTO users (id, first_name, last_name, biography) VALUES (?, ?, ?, ?)",
		u.ID, u.FirstName, u.LastName, u.Biography,
	)
	return err
}

// Atualiza um usuário
func updateUser(id string, u User) error {
	_, err := db.Exec(
		"UPDATE users SET first_name = ?, last_name = ?, biography = ? WHERE id = ?",
		u.FirstName, u.LastName, u.Biography, id,
	)
	return err
}

// Deleta um usuário
func deleteUser(id string) error {
	_, err := db.Exec("DELETE FROM users WHERE id = ?", id)
	return err
}
