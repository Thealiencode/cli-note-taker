package main

import (
	"database/sql"
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"

	_ "modernc.org/sqlite"
)

const dbFile = "notes.db"

func initDB() *sql.DB {
	db, err := sql.Open("sqlite", dbFile)
	if err != nil {
		panic(err)
	}

	createTable := `
	CREATE TABLE IF NOT EXISTS notes (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		content TEXT NOT NULL,
		created_at DATATIME NOT NULL 
	);
	`

	if _, err := db.Exec(createTable); err != nil {
		panic(err)
	}

	return db
}

func listNotes(db *sql.DB) {
	rows, err := db.Query(`SELECT id, content, created_at from notes ORDER BY id`)

	if err != nil {
		fmt.Println("Error fetching notes:", err)
		return
	}

	defer rows.Close()

	foundAny := false

	fmt.Println("📝 Your Notes:")
	for rows.Next() {
		foundAny = true

		var id int
		var content string
		var createdAt string
		rows.Scan(&id, &content, &createdAt)
		fmt.Printf("[%d] %s (created: %s)\n", id, content, createdAt)
	}

	if !foundAny {
		fmt.Println("No notes found")
		return
	}

}

func deleteNoteById(db *sql.DB, id int) {
	res, err := db.Exec("DELETE FROM notes where id = ?", id)
	if err != nil {
		fmt.Println("Error deleting note:", err)
		return
	}

	count, _ := res.RowsAffected()
	if count == 0 {
		fmt.Println("❌ Note not found.")
		return
	}

	fmt.Printf("🗑️ Deleted note with ID %d\n", id)

}

func addNote(db *sql.DB, content string) {
	_, err := db.Exec(`INSERT INTO notes(content, created_at) VALUES ( ?,? )`, content, time.Now())

	if err != nil {
		fmt.Println("Error adding note:", err)
		return
	}

	fmt.Println("✅ Note added:", content)
}

func searchNotes(db *sql.DB, keyword string) {
	rows, err := db.Query("SELECT id, content, created_at from notes where content LIKE ? ORDER BY created_at DESC", "%"+keyword+"%")

	if err != nil {
		fmt.Println("Error searching note:", err)
		return
	}
	defer rows.Close()

	foundAny := false
	fmt.Printf("🔍 Searching for \"%s\"...\n", keyword)

	for rows.Next() {
		var (
			id        int
			content   string
			createdAt string
		)

		rows.Scan(&id, &content, &createdAt)
		fmt.Printf("[%d] %s (Created: %s)\n", id, content, createdAt)
		foundAny = true
	}
	if !foundAny {
		fmt.Println("No Matching notes found")
	}

}

func countNotes(db *sql.DB) {
	var count int

	err := db.QueryRow(`SELECT count(id) from  notes`).Scan(&count)
	if err != nil {
		fmt.Println("Error getting notes count")
		return
	}

	noteWord := "notes"
	if count == 1 {
		noteWord = "note"
	}

	fmt.Printf("You have %d %s\n", count, noteWord)

}

func main() {
	if len(os.Args) < 2 {
		fmt.Println("usage: nodecli [add|list|delete|count]")
		return
	}

	db := initDB()
	defer db.Close()

	var command string = os.Args[1]

	switch command {
	case "add":
		if len(os.Args) < 3 {
			fmt.Println("Usage: notecli add \"note content\"")
			return
		}
		content := os.Args[2:]
		var contentAsString string = strings.Join(content, " ")

		addNote(db, contentAsString)

	case "list":
		listNotes(db)

	case "delete":
		if len(os.Args) < 3 {
			fmt.Println("Usage: notecli delete <id>")
			return
		}

		id, err := strconv.Atoi(os.Args[2])
		if err != nil {
			fmt.Println("❌ Invalid ID.")
		}
		deleteNoteById(db, id)

	case "search":
		if len(os.Args) < 3 {
			fmt.Println("Usage: notecli search <keyword>")
			return
		}
		keyword := strings.Join(os.Args[2:], " ")
		searchNotes(db, keyword)
	case "count":
		countNotes(db)

	default:
		fmt.Println("Unknown command", command)

		fmt.Println("Usage: nodtecli [add|list|delete|search|count]")

	}
}
