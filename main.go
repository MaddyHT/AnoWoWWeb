package main

import (
	"database/sql"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var tpl *template.Template

// render назначается в main(): либо парс шаблонов при старте, либо живая перезагрузка
var render func(w http.ResponseWriter, name string, d any)

var tplFuncs = template.FuncMap{
	"add": func(a, b int) int { return a + b },
}

type pageData struct {
	Title  string
	Error  string
	Notice string
	Email  string
	Logged bool
	Lang   string
}

// T — перевод строки на языке текущей страницы; в шаблонах: {{.T "key"}}
func (d pageData) T(key string) string { return tr(d.Lang, key) }

// loadTemplatesOnce — обычный режим: шаблоны читаются один раз при старте
func loadTemplatesOnce() {
	tpl = template.Must(template.New("").Funcs(tplFuncs).ParseGlob("templates/*.html"))
	render = func(w http.ResponseWriter, name string, d any) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		if err := tpl.ExecuteTemplate(w, name, d); err != nil {
			log.Println("template:", err)
		}
	}
}

// renderDev — режим разработки: шаблоны перечитываются с диска на каждый запрос,
// правки HTML подхватываются по Ctrl+F5 без перезапуска
func renderDev(w http.ResponseWriter, name string, d any) {
	t, err := template.New("").Funcs(tplFuncs).ParseGlob("templates/*.html")
	if err != nil {
		log.Println("template:", err)
		http.Error(w, "Ошибка шаблона (см. лог)", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, name, d); err != nil {
		log.Println("template:", err)
	}
}

func page(w http.ResponseWriter, r *http.Request, title string) pageData {
	email, logged := getSession(r)
	return pageData{Title: title, Email: email, Logged: logged, Lang: userLang(w, r)}
}

func requireLogin(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if _, ok := getSession(r); !ok {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		}
		next(w, r)
	}
}

func validEmail(s string) bool {
	if len(s) < 5 || len(s) > 254 || strings.Count(s, "@") != 1 {
		return false
	}
	local, domain, _ := strings.Cut(s, "@")
	if local == "" || domain == "" || !strings.Contains(domain, ".") {
		return false
	}
	for _, c := range s {
		if c <= ' ' || c == '"' || c == '\'' || c == '\\' || c >= 0x7f {
			return false
		}
	}
	return true
}

// Без пробелов и кавычек: пароль попадает в консольную команду SOAP.
// Если захотите разрешить пробелы — возьмите вариант команды в кавычках.
func validPassword(p string) bool {
	if len(p) < cfg.MinPassLen || len(p) > cfg.MaxPassLen {
		return false
	}
	for _, c := range p {
		if c == ' ' || c == '"' || c == '\'' || c == '\\' || c < 0x20 {
			return false
		}
	}
	return true
}

func main() {
	// Конфиг — самой первой строкой, до любых подключений
	loadConfig("config.json")

	// Режим разработки: portal.exe -dev — правки шаблонов подхватываются без рестарта
	devMode := len(os.Args) > 1 && os.Args[1] == "-dev"
	if devMode {
		render = renderDev
		log.Println("Режим разработки: живая перезагрузка шаблонов включена")
	} else {
		loadTemplatesOnce()
	}

	if err := initDB(); err != nil {
		log.Fatal("БД: ", err)
	}
	defer db.Close()

	mux := http.NewServeMux()

	// Статика с диска: правки CSS и картинок подхватываются без пересборки
	mux.Handle("/static/", http.StripPrefix("/static/",
		http.FileServer(http.Dir("static"))))

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		if _, ok := getSession(r); ok {
			http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		} else {
			http.Redirect(w, r, "/login", http.StatusSeeOther)
		}
	})
	mux.HandleFunc("/register", registerHandler)
	mux.HandleFunc("/login", loginHandler)
	mux.HandleFunc("/logout", logoutHandler)
	mux.HandleFunc("/dashboard", requireLogin(dashboardHandler))
	mux.HandleFunc("/changepass", requireLogin(changepassHandler))
	mux.HandleFunc("/stats", statsHandler)
	mux.HandleFunc("/characters", requireLogin(charactersHandler))
	mux.HandleFunc("/characters/fix", requireLogin(fixHandler))
	mux.HandleFunc("/download", requireLogin(downloadHandler))
	mux.HandleFunc("/download/launcher", requireLogin(launcherFileHandler))

	log.Println("Сайт запущен на http://localhost", cfg.ListenAddr)
	log.Fatal(http.ListenAndServe(cfg.ListenAddr, mux))
}

func registerHandler(w http.ResponseWriter, r *http.Request) {
	d := page(w, r, "")
	d.Title = tr(d.Lang, "register")

	// Вошедшему регистрация не нужна — отправляем в кабинет
	if d.Logged {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	switch r.Method {
	case http.MethodGet:
		render(w, "register", d)
		return
	case http.MethodPost:
	default:
		http.Error(w, tr(d.Lang, "method_not_allowed"), http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()
	email := strings.TrimSpace(r.FormValue("email"))
	pass := r.FormValue("password")
	pass2 := r.FormValue("password2")

	switch {
	case !validEmail(email):
		d.Error = tr(d.Lang, "err_email")
	case pass != pass2:
		d.Error = tr(d.Lang, "err_pass_mismatch")
	case !validPassword(pass):
		d.Error = trf(d.Lang, "err_pass_rules", cfg.MinPassLen, cfg.MaxPassLen)
	}
	if d.Error != "" {
		d.Email = email
		render(w, "register", d)
		return
	}

	emailU := strings.ToUpper(email)
	exists, err := emailExists(emailU)
	if err != nil {
		log.Println("db:", err)
		d.Error, d.Email = tr(d.Lang, "err_db"), email
		render(w, "register", d)
		return
	}
	if exists {
		d.Error, d.Email = tr(d.Lang, "err_email_exists"), email
		render(w, "register", d)
		return
	}

	// Аккаунт создаёт само ядро — со всеми связками account/game_account
	out, err := soapCommand(fmt.Sprintf(cmdCreateLogin, emailU, pass))
	if err != nil {
		d.Error = trf(d.Lang, "err_soap", err.Error())
		render(w, "register", d)
		return
	}
	if strings.Contains(strings.ToLower(out), "created") {
		d.Notice = trf(d.Lang, "notice_created", out)
	} else {
		d.Error = trf(d.Lang, "notice_server", out)
	}
	render(w, "register", d)
}

func loginHandler(w http.ResponseWriter, r *http.Request) {
	d := page(w, r, "")
	d.Title = tr(d.Lang, "login")

	// Уже вошедший — нечего логинить снова
	if d.Logged {
		http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
		return
	}

	switch r.Method {
	case http.MethodGet:
		render(w, "login", d)
		return
	case http.MethodPost:
	default:
		http.Error(w, tr(d.Lang, "method_not_allowed"), http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()
	email := strings.TrimSpace(r.FormValue("email"))
	pass := r.FormValue("password")

	_, srpVersion, locked, salt, verifier, err := getAuthData(email)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		log.Println("db:", err)
		d.Error = tr(d.Lang, "err_db")
		render(w, "login", d)
		return
	}
	if errors.Is(err, sql.ErrNoRows) || !verifySRP6(email, pass, srpVersion, salt, verifier) {
		d.Error = tr(d.Lang, "err_creds")
		render(w, "login", d)
		return
	}
	if locked {
		d.Error = tr(d.Lang, "err_locked")
		render(w, "login", d)
		return
	}
	setSession(w, strings.ToUpper(email))
	http.Redirect(w, r, "/dashboard", http.StatusSeeOther)
}

func changepassHandler(w http.ResponseWriter, r *http.Request) {
	d := page(w, r, "")
	d.Title = tr(d.Lang, "change_pass")
	switch r.Method {
	case http.MethodGet:
		render(w, "changepass", d)
		return
	case http.MethodPost:
	default:
		http.Error(w, tr(d.Lang, "method_not_allowed"), http.StatusMethodNotAllowed)
		return
	}
	r.ParseForm()
	oldPass := r.FormValue("old_password")
	newPass := r.FormValue("password")
	newPass2 := r.FormValue("password2")

	if newPass != newPass2 {
		d.Error = tr(d.Lang, "err_new_pass_mismatch")
		render(w, "changepass", d)
		return
	}
	if !validPassword(newPass) {
		d.Error = trf(d.Lang, "err_new_pass_rules", cfg.MinPassLen, cfg.MaxPassLen)
		render(w, "changepass", d)
		return
	}

	_, srpVersion, _, salt, verifier, err := getAuthData(d.Email)
	if err != nil {
		log.Println("db:", err)
		d.Error = tr(d.Lang, "err_db")
		render(w, "changepass", d)
		return
	}
	if !verifySRP6(d.Email, oldPass, srpVersion, salt, verifier) {
		d.Error = tr(d.Lang, "err_old_pass")
		render(w, "changepass", d)
		return
	}

	out, err := soapCommand(fmt.Sprintf(cmdSetLoginPass, strings.ToUpper(d.Email), newPass))
	if err != nil {
		d.Error = trf(d.Lang, "err_soap", err.Error())
		render(w, "changepass", d)
		return
	}
	d.Notice = trf(d.Lang, "notice_pass_changed", out)
	render(w, "changepass", d)
}

func dashboardHandler(w http.ResponseWriter, r *http.Request) {
	d := page(w, r, "")
	d.Title = tr(d.Lang, "dashboard_h1")
	render(w, "dashboard", d)
}

func logoutHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPost {
		clearSession(w)
	}
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}

func downloadHandler(w http.ResponseWriter, r *http.Request) {
	d := page(w, r, "")
	d.Title = tr(d.Lang, "dl_h1")
	render(w, "download", d)
}

// Раздача лаунчера только авторизованным: файл лежит вне /static/,
// и путь до него попадает сюда только после requireLogin
func launcherFileHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, filepath.Join("files", "WoWMaddyHT-Launcher.zip"))
}
