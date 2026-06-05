package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"time"

	appdb "babben-schlafen-tracken/db"
	"babben-schlafen-tracken/templates"
)

type sleepJS struct {
	Start int64  `json:"start"`
	End   *int64 `json:"end"`
}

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

		// Last 10 days
		now := time.Now()
		days := make([]templates.DayInfo, 10)
		for i := 0; i < 10; i++ {
			d := now.AddDate(0, 0, -i)
			midnight := time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local)
			var label string
			switch i {
			case 0:
				label = "Today"
			case 1:
				label = "Yesterday"
			default:
				label = d.Format("Mon · 2 Jan")
			}
			days[i] = templates.DayInfo{Label: label, DayStart: midnight.Unix()}
		}

		since10 := time.Now().AddDate(0, 0, -10).Unix()
		allSleeps, err := appdb.GetSleepsAfter(db, baby.ID, since10)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		jsSlice := make([]sleepJS, 0, len(allSleeps))
		for _, s := range allSleeps {
			js := sleepJS{Start: s.StartTime}
			if s.EndTime.Valid {
				v := s.EndTime.Int64
				js.End = &v
			}
			jsSlice = append(jsSlice, js)
		}
		sleepsJSON, _ := json.Marshal(jsSlice)

		var lastAwoken int64
		if baby.LastAwoken.Valid {
			lastAwoken = baby.LastAwoken.Int64
		}
		templates.Home(baby.Name, baby.Pic, asleep, since, string(sleepsJSON), days, lastAwoken).Render(r.Context(), w)
	}
}
