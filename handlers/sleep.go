package handlers

import (
	"database/sql"
	"net/http"
	"time"

	appdb "babben-schlafen-tracken/db"
	"babben-schlafen-tracken/templates"
)

func SleepStart(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		baby, err := appdb.GetBaby(db)
		if err != nil || baby == nil {
			http.Error(w, "no baby", http.StatusBadRequest)
			return
		}
		if err := appdb.StartSleep(db, baby.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		latest, _ := appdb.GetLatestSleep(db, baby.ID)
		since := time.Now().Unix()
		if latest != nil {
			since = latest.StartTime
		}
		templates.SleepStatus(true, since).Render(r.Context(), w)
	}
}

func SleepStop(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		baby, err := appdb.GetBaby(db)
		if err != nil || baby == nil {
			http.Error(w, "no baby", http.StatusBadRequest)
			return
		}
		latest, err := appdb.GetLatestSleep(db, baby.ID)
		if err != nil || latest == nil {
			http.Error(w, "no active sleep", http.StatusBadRequest)
			return
		}
		if err := appdb.StopSleep(db, latest.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		since := time.Now().Unix()
		templates.SleepStatus(false, since).Render(r.Context(), w)
	}
}
