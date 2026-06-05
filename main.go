package main

import (
	"embed"
	"io/fs"
	"log"
	"net/http"
	"os"

	appdb "babben-schlafen-tracken/db"
	"babben-schlafen-tracken/handlers"
)

//go:embed static
var staticFiles embed.FS

//go:generate go tool templ generate ./templates/...

func main() {
	if err := os.MkdirAll("data", 0755); err != nil {
		log.Fatal("mkdir data:", err)
	}
	database, err := appdb.Open("data/database.db")
	if err != nil {
		log.Fatal("open db:", err)
	}
	defer database.Close()

	staticFS, _ := fs.Sub(staticFiles, "static")

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(staticFS))))

	mux.HandleFunc("GET /", handlers.Home(database))
	mux.HandleFunc("GET /setup", handlers.SetupGet(database))
	mux.HandleFunc("POST /setup", handlers.SetupPost(database))
	mux.HandleFunc("POST /sleep/start", handlers.SleepStart(database))
	mux.HandleFunc("POST /sleep/stop", handlers.SleepStop(database))
	mux.HandleFunc("GET /sleep/edit", handlers.EditGet(database))
	mux.HandleFunc("POST /sleep/edit", handlers.EditPost(database))
	mux.HandleFunc("DELETE /sleep/latest", handlers.DeleteLatest(database))

	log.Println("listening on :8080")
	log.Fatal(http.ListenAndServe(":8080", mux))
}
