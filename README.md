# Go NoteTaker CLI

A simple command-line note-taking application written in Go using SQLite for storage.  
You can add, list, count, and delete notes directly from your terminal.

---

## Features

- 📌 Add new notes  
- 📜 List all saved notes  
- 🔢 Count the total number of notes  
- ❌ Delete notes by ID  
- 💾 Persistent storage using SQLite

---

## Requirements

- **Go** 1.20+  
- **SQLite3** installed on your system

---

## Installation

1. Clone the repository:
   ```bash
   git clone https://github.com/yourusername/gonotetaker.git
   cd gonotetaker
   ```

2. Install dependencies:
   ```bash
   go mod tidy
   ```

3. Build the binary:
   ```bash
   go build -o notetaker main.go
   ```

---

## Usage

### Add a new note
```bash
./notetaker add "This is my first note"
```

### List all notes
```bash
./notetaker list
```

### Count all notes
```bash
./notetaker count
```

### Delete a note by ID
```bash
./notetaker delete 2
```

---

## Example

```bash
$ ./notetaker add "Learn Go channels"
Note added successfully.

$ ./notetaker add "Finish Go project"
Note added successfully.

$ ./notetaker list
1: Learn Go channels
2: Finish Go project

$ ./notetaker count
You have 2 notes.

$ ./notetaker delete 1
Note deleted successfully.

$ ./notetaker list
2: Finish Go project
```

---

## Project Structure

```
.
├── main.go          # CLI command parsing
├── db.go            # Database initialization and connection
├── notes.go         # Note-related functions (add, list, delete, count)
├── go.mod
└── README.md
```

---

## How It Works

- Uses SQLite as a local database.
- Creates a `notes` table if it doesn't exist.
- Stores each note with an `id` and `content`.
- All commands are run from the terminal.

---

## Possible Improvements

- ✨ Add search functionality
- 🗂️ Support tagging notes
- 📅 Add created/updated timestamps
- 📤 Export notes to JSON/Markdown

---

## License

MIT License.  
Feel free to use and modify this project.
