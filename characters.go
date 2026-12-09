package main

import (
	"log"
	"net/http"
)

type charactersPage struct {
	pageData
	Rows   []charRow
	Status string
}

func charactersHandler(w http.ResponseWriter, r *http.Request) {
	d := charactersPage{pageData: page(w, r, "Мои персонажи")}

	switch r.URL.Query().Get("msg") {
	case "ok":
		d.Status = "Персонаж перемещён к точке возрождения."
	case "online":
		d.Status = "Персонаж в игре — выйдите из мира и повторите."
	case "notfound":
		d.Status = "Персонаж не найден или не принадлежит вашему аккаунту."
	case "nohome":
		d.Status = "У персонажа нет точки привязки (сначала посетите таверну в игре)."
	case "error":
		d.Status = "Не удалось переместить персонажа, подробности в логе."
	}

	rows, err := getUserCharacters(d.Email)
	if err != nil {
		log.Println("characters:", err)
		d.Error = "Не удалось получить список персонажей."
	}
	d.Rows = rows
	render(w, "characters", d)
}

func fixHandler(w http.ResponseWriter, r *http.Request) {
	p := page(w, r, "")
	if r.Method != http.MethodPost {
		http.Redirect(w, r, "/characters", http.StatusSeeOther)
		return
	}

	msg := "ok"
	if err := fixCharacter(p.Email, r.FormValue("name")); err != nil {
		switch err {
		case errNotOwner:
			msg = "notfound"
		case errOnline:
			msg = "online"
		case errNoHomebind:
			msg = "nohome"
		default:
			msg = "error"
			log.Println("fix:", err)
		}
	}
	http.Redirect(w, r, "/characters?msg="+msg, http.StatusSeeOther)
}
