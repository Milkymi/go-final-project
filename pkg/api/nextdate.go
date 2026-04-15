package api

import (
	"errors"
	"net/http"
	"strconv"
	"strings"
	"time"
)

const dateFormat = "20060102"

func NextDate(now time.Time, dstart string, repeat string) (string, error) {
	date, err := time.Parse(dateFormat, dstart)
	if err != nil {
		return "", err
	}

	if repeat == "" {
		return "", errors.New("repeat is empty")
	}

	parts := strings.Split(repeat, " ")
	if len(parts) == 0 || parts[0] == "" {
		return "", errors.New("недопустимый формат повтора")
	}

	if parts[0] == "d" {
		if len(parts) != 2 {
			return "", errors.New("не указан интервал в днях")
		}
		interval, err := strconv.Atoi(parts[1])
		if err != nil {
			return "", err
		}
		if interval > 400 {
			return "", errors.New("превышен максимально допустимый интервал")
		}
		if interval <= 0 {
			return "", errors.New("недопустимый интервал")
		}

		for {
			date = date.AddDate(0, 0, interval)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil
	}

	if parts[0] == "y" {
		for {
			date = date.AddDate(1, 0, 0)
			if afterNow(date, now) {
				break
			}
		}
		return date.Format(dateFormat), nil
	}

	return "", errors.New("недопустимый формат")
}

func afterNow(date, now time.Time) bool {
	return date.After(now)
}

func nextDayHandler(w http.ResponseWriter, r *http.Request) {
	nowStr := r.FormValue("now")
	date := r.FormValue("date")
	repeat := r.FormValue("repeat")

	var now time.Time

	if nowStr == "" {
		now = time.Now()
	} else {
		parsed, err := time.Parse(dateFormat, nowStr)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		now = parsed
	}

	next, err := NextDate(now, date, repeat)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.Write([]byte(next))
}
