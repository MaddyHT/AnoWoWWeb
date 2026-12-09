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

// Порядок опций сортировки в выпадающем списке
var sortOpts = []opt{
	{"level", "Уровень"},
	{"money", "Деньги"},
	{"time", "Время игры"},
	{"kills", "Убийства"},
	{"honor", "Очки чести"},
}

func statsHandler(w http.ResponseWriter, r *http.Request) {
	d := statsPage{pageData: page(w, r, "Статистика игроков")}
	d.Race = r.FormValue("race")
	d.Class = r.FormValue("class")
	d.Level = r.FormValue("level")
	d.Sort = r.FormValue("sort")
	d.ShowBots = r.FormValue("bots") == "1"

	// Опции для выпадающих списков (в порядке ID)
	for _, id := range raceOrder {
		d.RaceOpts = append(d.RaceOpts, opt{strconv.Itoa(id), raceNames[id]})
	}
	for _, id := range []int{1, 2, 3, 4, 5, 7, 8, 9, 11} {
		d.ClassOpts = append(d.ClassOpts, opt{strconv.Itoa(id), classNames[id]})
	}
	for _, lr := range levelRanges {
		d.LevelOpts = append(d.LevelOpts, lr.label)
	}
	d.SortOpts = sortOpts

	rows, err := getTopCharacters(d.Race, d.Class, d.Level, d.Sort, d.ShowBots)
	if err != nil {
		log.Println("stats:", err)
		d.Error = "Не удалось получить статистику (проверьте имя базы characters в config.go)."
	}
	d.Rows = rows
	render(w, "stats", d)
}
