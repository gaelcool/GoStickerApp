package main

import (
	"database/sql"
	"encoding/base64"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"text/template"

	_ "modernc.org/sqlite"
)

func home(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("index.html"))
	tmpl.Execute(w, map[string]string{"PageTitle": "Home"})
}

func install(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("install.html"))
	tmpl.Execute(w, map[string]string{"PageTitle": "Installer"})
}
func uploadpage(w http.ResponseWriter, r *http.Request) {
	tmpl := template.Must(template.ParseFiles("upload.html"))
	tmpl.Execute(w, map[string]string{"PageTitle": "uploader"})
}

func installdb(w http.ResponseWriter, r *http.Request) {
	var log string
	schema, err := os.ReadFile("data.sql")
	if err != nil {
		log += `<p class="err">Bad sql or nonexistant: ` + err.Error() + "</p>"
		w.Write([]byte(log))
		return
	}
	log += `<p class="ok">Read the schema OK</p>`
	db, err := sql.Open("sqlite", "./stickers.db")
	if err != nil {
		log += `<p class="err">Unable to open the db: ` + err.Error() + "</p>"
		w.Write([]byte(log))
		return
	}
	defer db.Close()
	queries := strings.Split(string(schema), ";")
	for _, q := range queries {
		q = strings.TrimSpace(q)
		if q == "" {
			continue
		}
		_, err := db.Exec(q)
		if err != nil {
			log += `<p class="err">Error running: ` + q + "<br>" + err.Error() + "</p>"
			w.Write([]byte(log))
			return
		}
		words := strings.Fields(q)
		if len(words) >= 3 {
			log += `<p class="ok">OK: ` + words[0] + " " + words[1] + " " + words[2] + "</p>"
		}
	}
	log += `<p class="ok">Schema was executed</p>`
	w.Write([]byte(log))
}

func upload(w http.ResponseWriter, r *http.Request) {
	var log string
	storedname := strings.TrimSpace(r.FormValue("filename"))
	storedname = strings.TrimSuffix(storedname, ".webp")
	if storedname == "" {
		log += `<p class="err">Empty filename</p>`
		w.Write([]byte(log))
		return
	}
	file, _, err := r.FormFile("data")
	if err != nil {
		log += `<p class="err">No file uploaded: ` + err.Error() + "</p>"
		w.Write([]byte(log))
		return
	}
	defer file.Close()
	raw, err := io.ReadAll(file)
	if err != nil {
		log += `<p class="err">Could not read uploaded file: ` + err.Error() + "</p>"
		w.Write([]byte(log))
		return
	}
	b64 := base64.StdEncoding.EncodeToString(raw)
	db, err := sql.Open("sqlite", "./stickers.db")
	if err != nil {
		log += `<p class="err">Unable to open the db</p>`
		w.Write([]byte(log))
		return
	}
	defer db.Close()
	_, err = db.Exec(
		"INSERT INTO stickers ( storedName, data ) VALUES ( ?, ?)",
		storedname, b64,
	)
	if err != nil {
		log += `<p class="err">Insert failed: ` + err.Error() + "</p>"
		w.Write([]byte(log))
		return
	}
	log += `<p class="ok">Succeeded in inserting your sticker as b64 data, yipeee!!</p>`
	w.Write([]byte(log))
}

func deletedb(w http.ResponseWriter, r *http.Request) {
	var log string
	if _, err := os.Stat("./stickers.db"); err != nil {
		log += `<p class="err">No db to nuke: ` + err.Error() + "</p>"
		w.Write([]byte(log))
		return
	}
	if err := os.Remove("./stickers.db"); err != nil {
		log += `<p class="err">Unable to remove the db: ` + err.Error() + "</p>"
		w.Write([]byte(log))
		return
	}
	log += `<p class="ok">Nuked stickers.db</p>`
	w.Write([]byte(log))
}

func fetchSticker(w http.ResponseWriter, r *http.Request) {
	q := strings.TrimSuffix(r.FormValue("storedName"), ".webp")
	db, err := sql.Open("sqlite", "./stickers.db")
	if err != nil {
		var log string
		log += `<p class="err">could not open database</p>`
		w.Write([]byte(log))
		return
	}
	defer db.Close()

	var data string
	err = db.QueryRow("SELECT data FROM stickers WHERE storedName LIKE ?", q).Scan(&data)
	if err != nil {
		var log string
		log += `<p class="err">sticker not found</p>`
		w.Write([]byte(log))
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprintf(w, `<div id="the-result-img"><img src="data:image/webp;base64,%s" width="128" alt="Sticker"></div>`, data)
}

func main() {
	handle := http.NewServeMux()
	handle.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.Dir("./static/"))))
	handle.HandleFunc("GET /{$}", home)
	handle.HandleFunc("GET /install", install)
	handle.HandleFunc("POST /install/db", installdb)
	handle.HandleFunc("GET /upload", uploadpage)
	handle.HandleFunc("GET /delete/db", deletedb)
	handle.HandleFunc("POST /upload", upload)
	handle.HandleFunc("GET /sticker", fetchSticker)
	http.ListenAndServe(":7200", handle)
}
