package main

import (
	"log"
	"net/http"
)

func main() {
	initDB() // conecta e cria a tabela

	mux := http.NewServeMux()

	mux.HandleFunc("GET /users", handleGetUsers)
	mux.HandleFunc("GET /users/{id}", handleGetUser)
	mux.HandleFunc("POST /users", handleCreateUser)
	mux.HandleFunc("PUT /users/{id}", handleUpdateUser)
	mux.HandleFunc("DELETE /users/{id}", handleDeleteUser)

	log.Println("Servidor rodando em http://localhost:8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
