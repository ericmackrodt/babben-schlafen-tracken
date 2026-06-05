package handlers

import (
	"database/sql"
	"net/http"
	"strconv"
	"time"

	appdb "babben-schlafen-tracken/db"
	"babben-schlafen-tracken/templates"
)

func EditGet(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		baby, err := appdb.GetBaby(db)
		if err != nil || baby == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}
		latest, err := appdb.GetLatestSleep(db, baby.ID)
		if err != nil || latest == nil {
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		ongoing := !latest.EndTime.Valid
		var endEpoch int64
		if !ongoing {
			endEpoch = latest.EndTime.Int64
		}

		// Compute minimum allowed start time: max(prev.EndTime, last_awoken)
		var minStartEpoch int64
		prev, _ := appdb.GetSleepBefore(db, baby.ID, latest.ID)
		if prev != nil && prev.EndTime.Valid {
			minStartEpoch = prev.EndTime.Int64
		}
		if baby.LastAwoken.Valid && baby.LastAwoken.Int64 > minStartEpoch {
			minStartEpoch = baby.LastAwoken.Int64
		}

		templates.Edit(latest.ID, latest.StartTime, endEpoch, ongoing, minStartEpoch).Render(r.Context(), w)
	}
}

func EditPost(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if err := r.ParseForm(); err != nil {
			http.Error(w, "bad form", http.StatusBadRequest)
			return
		}

		sleepID, _ := strconv.ParseInt(r.FormValue("sleep_id"), 10, 64)
		newStart, _ := strconv.ParseInt(r.FormValue("start_epoch"), 10, 64)

		var newEnd sql.NullInt64
		if raw := r.FormValue("end_epoch"); raw != "" && raw != "0" {
			if v, _ := strconv.ParseInt(raw, 10, 64); v > 0 {
				newEnd = sql.NullInt64{Int64: v, Valid: true}
			}
		}

		baby, err := appdb.GetBaby(db)
		if err != nil || baby == nil {
			http.Error(w, "no baby", http.StatusBadRequest)
			return
		}

		// Server-side validation (defence against bypassing client validation)
		prev, err := appdb.GetSleepBefore(db, baby.ID, sleepID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var minStart int64
		if prev != nil && prev.EndTime.Valid {
			minStart = prev.EndTime.Int64
		}
		if baby.LastAwoken.Valid && baby.LastAwoken.Int64 > minStart {
			minStart = baby.LastAwoken.Int64
		}
		if minStart > 0 && newStart < minStart {
			http.Error(w, "start time is too early", http.StatusBadRequest)
			return
		}
		if newEnd.Valid && newEnd.Int64 > time.Now().Unix() {
			http.Error(w, "end time cannot be in the future", http.StatusBadRequest)
			return
		}

		if err := appdb.UpdateSleep(db, sleepID, newStart, newEnd); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func DeleteLatest(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		baby, err := appdb.GetBaby(db)
		if err != nil || baby == nil {
			http.Error(w, "no baby", http.StatusBadRequest)
			return
		}
		latest, err := appdb.GetLatestSleep(db, baby.ID)
		if err != nil || latest == nil {
			w.Header().Set("HX-Redirect", "/")
			w.WriteHeader(http.StatusOK)
			return
		}
		if err := appdb.DeleteSleep(db, latest.ID); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("HX-Redirect", "/")
		w.WriteHeader(http.StatusOK)
	}
}
