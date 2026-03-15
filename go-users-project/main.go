package main

import (
	"database/sql"
	"log"
	"net/http"

	_ "github.com/lib/pq"
)

func main() {

	connStr := "host=localhost port=5432 user=ayaulym password=1234 dbname=users sslmode=disable"

	db, err := sql.Open("postgres", connStr)
	if err != nil {
		log.Fatal(err)
	}

	err = db.Ping()
	if err != nil {
		log.Fatal("Cannot connect to database:", err)
	}

	repo := &Repository{db: db}
	handler := &Handler{repo: repo}

	http.HandleFunc("/users", handler.GetUsers)
	http.HandleFunc("/common-friends", handler.GetCommonFriends)

	log.Println("Server started on :8080")

	log.Fatal(http.ListenAndServe(":8080", nil))
}
