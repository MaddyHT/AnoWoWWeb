package main

import (
	"log"
	"net/http"
	"strconv"
)

type opt struct {
	Value, Label string
}

type statsPage struct {
	pageData
	Race, Class, Level, Sort string
	ShowBots                 bool
	Rows                     []charRow
	RaceOpts                 []opt
	ClassOpts                []opt
	LevelOpts                []string
	SortOpts                 []opt
}

// sortOptsFor — подписи сортировки на языке страницы
func sortOptsFor(lang string) []opt {
	return []opt{
		{"level", tr(lang, "sort_level")},
		{"money", tr(lang, "sort_money")},
		{"time", tr(lang, "sort_time")},
		{"kills", tr(lang, "sort_kills")},
		{"honor", tr(lang, "sort_honor")},
	}
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	d := statsPage{pageData: page(w, r, "")}
	d.Title = tr(d.Lang, "stats_title")

	d.Race = r.FormValue("race")
	d.Class = r.FormValue("class")
	d.Level = r.FormValue("level")
	d.Sort = r.FormValue("sort")
	d.ShowBots = r.FormValue("bots") == "1"

	// Опции для выпадающих списков (в порядке ID, на языке страницы)
	for _, id := range raceOrder {
		d.RaceOpts = append(d.RaceOpts, opt{strconv.Itoa(id), raceName(d.Lang, id)})
	}
	for _, id := range []int{1, 2, 3, 4, 5, 7, 8, 9, 11} {
		d.ClassOpts = append(d.ClassOpts, opt{strconv.Itoa(id), className(d.Lang, id)})
	}
	for _, lr := range levelRanges {
		d.LevelOpts = append(d.LevelOpts, lr.label)
	}
	d.SortOpts = sortOptsFor(d.Lang)

	rows, err := getTopCharacters(d.Lang, d.Race, d.Class, d.Level, d.Sort, d.ShowBots)
	if err != nil {
		log.Println("stats:", err)
		d.Error = tr(d.Lang, "stats_error")
	}
	d.Rows = rows
	render(w, "stats", d)
}
