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
	d := charactersPage{pageData: page(w, r, "")}
	d.Title = tr(d.Lang, "chars_title")

	switch r.URL.Query().Get("msg") {
	case "ok":
		d.Status = tr(d.Lang, "fix_ok")
	case "online":
		d.Status = tr(d.Lang, "fix_online")
	case "notfound":
		d.Status = tr(d.Lang, "fix_notfound")
	case "nohome":
		d.Status = tr(d.Lang, "fix_nohome")
	case "error":
		d.Status = tr(d.Lang, "fix_error")
	}

	rows, err := getUserCharacters(d.Email, d.Lang)
	if err != nil {
		log.Println("characters:", err)
		d.Error = tr(d.Lang, "chars_error")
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
