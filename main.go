package main

import (
	"database/sql"
	"fmt"
	"net/http"

	_ "modernc.org/sqlite" // Lightweight SQLite driver
)

func main() {
	// 1. Setup Database
	db, err := sql.Open("sqlite", "survey.db")
	if err != nil {
		panic(err)
	}
	defer db.Close()

	// Create table if it doesn't exist
	statement, _ := db.Prepare("CREATE TABLE IF NOT EXISTS responses (id INTEGER PRIMARY KEY, answer TEXT)")
	statement.Exec()

	// 2. Serve Frontend
	fs := http.FileServer(http.Dir("./frontend"))
	http.Handle("/", fs)

	// 3. API Endpoint to Save Data
	http.HandleFunc("/submit", func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			answer := r.FormValue("answer")
			
			// Insert into DB
			ins, _ := db.Prepare("INSERT INTO responses (answer) VALUES (?)")
			ins.Exec(answer)

			fmt.Printf("Stored in DB: %s\n", answer)
			fmt.Fprint(w, "Saved to database!")
		}
	})

	fmt.Println("Full-stack server running at http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
