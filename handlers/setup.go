package handlers

import (
	"database/sql"
	"encoding/base64"
	"io"
	"net/http"
	"strconv"

	appdb "babben-schlafen-tracken/db"
	"babben-schlafen-tracken/templates"
)

func SetupGet(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		baby, err := appdb.GetBaby(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if baby != nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		templates.Setup().Render(r.Context(), w)
	}
}

func SetupPost(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			http.Error(w, "failed to parse form", http.StatusBadRequest)
			return
		}

		name := r.FormValue("name")
		dob := r.FormValue("dob")

		var pic string
		file, _, err := r.FormFile("pic")
		if err == nil {
			defer file.Close()
			data, err := io.ReadAll(file)
			if err == nil && len(data) > 0 {
				mime := http.DetectContentType(data)
				pic = "data:" + mime + ";base64," + base64.StdEncoding.EncodeToString(data)
			}
		}

		var lastAwoken sql.NullInt64
		if raw := r.FormValue("last_awoken"); raw != "" {
			if v, err := strconv.ParseInt(raw, 10, 64); err == nil && v > 0 {
				lastAwoken = sql.NullInt64{Int64: v, Valid: true}
			}
		}

		if err := appdb.CreateBaby(db, name, dob, pic, lastAwoken); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}
