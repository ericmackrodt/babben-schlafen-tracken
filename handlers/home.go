package handlers

import (
	"database/sql"
	"net/http"
	"time"

	appdb "babben-schlafen-tracken/db"
	"babben-schlafen-tracken/templates"
)

func Home(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		baby, err := appdb.GetBaby(db)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		if baby == nil {
			http.Redirect(w, r, "/setup", http.StatusSeeOther)
			return
		}

		latest, err := appdb.GetLatestSleep(db, baby.ID)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		var asleep bool
		var since int64
		switch {
		case latest != nil && !latest.EndTime.Valid:
			asleep = true
			since = latest.StartTime
		case latest != nil && latest.EndTime.Valid:
			asleep = false
			since = latest.EndTime.Int64
		case baby.LastAwoken.Valid:
			asleep = false
			since = baby.LastAwoken.Int64
		default:
			asleep = false
			since = time.Now().Unix()
		}

		templates.Home(baby.Name, baby.Pic, asleep, since).Render(r.Context(), w)
	}
}
