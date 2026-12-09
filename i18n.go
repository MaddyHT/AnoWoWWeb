package main

import (
	"fmt"
	"net/http"
)

type dict map[string]string

// messages — словари интерфейса. Ключ "ru" используется как фолбэк:
// если строки нет в словаре выбранного языка, показывается русская версия.
var messages = map[string]dict{
	"ru": {
		// Навигация
		"cabinet":         "Кабинет",
		"my_chars":        "Персонажи",
		"top_players_nav": "Топ игроков",
		"download_nav":    "Загрузка игры",
		"logout":          "Выйти",

		// Заголовки страниц
		"login":        "Вход",
		"register":     "Регистрация",
		"change_pass":  "Смена пароля",
		"dashboard_h1": "Личный кабинет",
		"dl_h1":        "Как начать играть",
		"stats_title":  "Статистика игроков",
		"stats_h1":     "ТОП-20 игроков",
		"chars_title":  "Мои персонажи",
		"chars_h1":     "Мои персонажи",

		// Формы
		"ph_email":        "Email (Battle.net логин)",
		"ph_pass":         "Пароль",
		"ph_pass_hint":    "Пароль (8–128 символов)",
		"ph_repeat_pass":  "Повторите пароль",
		"ph_old_pass":     "Старый пароль",
		"ph_new_pass":     "Новый пароль",
		"ph_repeat_new":   "Повторите новый пароль",
		"btn_login":       "Войти",
		"btn_create":      "Создать аккаунт",
		"btn_change_pass": "Сменить пароль",
		"account":         "Аккаунт",

		// Кабинет
		"logged_as":  "Вы вошли как",
		"same_creds": "Этот же email и пароль используйте для входа в игру.",

		// Страница загрузки
		"dl_step1_h":      "Шаг 1. Установите игру",
		"dl_step1":        "Подойдёт официальный клиент World of Warcraft 1.60.1 (сборка любая). Если игры нет — скачайте и установите приложение Battle.net",
		"dl_btn_bnet":     "⬇ Battle.net",
		"dl_install_to":   "и установите игру в папку, например",
		"dl_step2_h":      "Шаг 2. Загрузите лаунчер",
		"dl_step2":        "Лаунчер сам проверит версию клиента, подскажет, если патчей не хватает, и запустит игру с нужными настройками.",
		"dl_btn_launcher": "⬇ Скачать лаунчер (WoWMaddyHT-Launcher.zip)",
		"dl_hint":         "Файл доступен только авторизованным игрокам — вы уже вошли.",
		"dl_step4_h":      "Шаг 4. Запуск",
		"dl_step4_pre":    "Запустите лаунчер, введите",
		"creds":           "email и пароль",
		"dl_step4_post":   ", которые вы регистрировали на портале, — и в игру.",
		"dl_trouble_h":    "Если возникли проблемы",
		"dl_trouble1":     "«Неверный пароль» — учтите, что регистрация на портале и в игре — один и тот же аккаунт.",
		"dl_trouble2":     "Остальное — пишите в Discord сервера или на форум.",

		// Подвал
		"footer": "Anocore — самообслуживание персонажей",

		// Страница статистики: фильтры
		"f_race":      "Раса",
		"f_class":     "Класс",
		"f_level":     "Уровень",
		"f_sort":      "Сортировка",
		"all_races":   "Все расы",
		"all_classes": "Все классы",
		"any_level":   "Любой",
		"btn_show":    "Показать",
		"show_bots":   "Показать ботов",

		// Сортировка
		"sort_level": "Уровень",
		"sort_money": "Деньги",
		"sort_time":  "Время игры",
		"sort_kills": "Убийства",
		"sort_honor": "Очки чести",

		// Заголовки таблиц
		"th_name":  "Имя",
		"th_class": "Класс",
		"th_level": "Ур.",
		"th_money": "Деньги",
		"th_time":  "Время игры",
		"th_kills": "Убийств",
		"th_honor": "Честь",
		"th_slot":  "Слот",

		// Страница персонажей
		"fix_btn":   "Исправить",
		"fix_title": "Переместить к точке возрождения",
		"no_chars":  "Персонажей пока нет — создайте первого в игре!",

		// Статусы «исправления» персонажа
		"fix_ok":       "Персонаж перемещён к точке возрождения.",
		"fix_online":   "Персонаж в игре — выйдите из мира и повторите.",
		"fix_notfound": "Персонаж не найден или не принадлежит вашему аккаунту.",
		"fix_nohome":   "У персонажа нет точки привязки (сначала посетите таверну в игре).",
		"fix_error":    "Не удалось переместить персонажа, подробности в логе.",
		"chars_error":  "Не удалось получить список персонажей.",

		// Ошибки статистики
		"stats_error": "Не удалось получить статистику (проверьте имя базы characters в config.go).",
		"no_results":  "Никого не найдено по этим фильтрам.",

		// Ошибки регистрации/входа/пароля
		"err_email":             "Адрес email некорректен.",
		"err_pass_mismatch":     "Пароли не совпадают.",
		"err_pass_rules":        "Пароль должен быть от %d до %d символов, без пробелов и кавычек.",
		"err_new_pass_mismatch": "Новые пароли не совпадают.",
		"err_new_pass_rules":    "Новый пароль должен быть от %d до %d символов, без пробелов и кавычек.",
		"err_db":                "Ошибка базы данных.",
		"err_email_exists":      "Такой email уже зарегистрирован.",
		"err_soap":              "Не удалось связаться с игровым сервером: %s",
		"notice_created":        "Аккаунт создан! %s",
		"notice_server":         "Игровой сервер ответил: %s",
		"err_creds":             "Неверный email или пароль.",
		"err_locked":            "Этот аккаунт заблокирован на игровом сервере.",
		"err_old_pass":          "Старый пароль неверен.",
		"notice_pass_changed":   "Пароль изменён. Для входа в игру используйте новый пароль. %s",

		// Прочее
		"method_not_allowed": "метод не поддерживается",

		// Единицы времени
		"unit_day":  "д.",
		"unit_hour": "ч.",
		"unit_min":  "м.",
	},
	"en": {
		// Navigation
		"cabinet":         "Dashboard",
		"my_chars":        "Characters",
		"top_players_nav": "Top Players",
		"download_nav":    "Play",
		"logout":          "Log out",

		// Page titles
		"login":        "Log In",
		"register":     "Sign Up",
		"change_pass":  "Change Password",
		"dashboard_h1": "My Account",
		"dl_h1":        "How to Start Playing",
		"stats_title":  "Player Statistics",
		"stats_h1":     "Top 20 Players",
		"chars_title":  "My Characters",
		"chars_h1":     "My Characters",

		// Forms
		"ph_email":        "Email (Battle.net login)",
		"ph_pass":         "Password",
		"ph_pass_hint":    "Password (8–128 characters)",
		"ph_repeat_pass":  "Repeat password",
		"ph_old_pass":     "Old password",
		"ph_new_pass":     "New password",
		"ph_repeat_new":   "Repeat new password",
		"btn_login":       "Log in",
		"btn_create":      "Create account",
		"btn_change_pass": "Change password",
		"account":         "Account",

		// Dashboard
		"logged_as":  "You are logged in as",
		"same_creds": "Use the same email and password to log in to the game.",

		// Download page
		"dl_step1_h":      "Step 1. Install the game",
		"dl_step1":        "The official World of Warcraft 1.60.1 client works (any build). If you don't have the game, download and install the Battle.net app",
		"dl_btn_bnet":     "⬇ Battle.net",
		"dl_install_to":   "and install the game into a folder, for example",
		"dl_step2_h":      "Step 2. Download the launcher",
		"dl_step2":        "The launcher checks the client version, tells you if patches are missing, and starts the game with the right settings.",
		"dl_btn_launcher": "⬇ Download launcher (WoWMaddyHT-Launcher.zip)",
		"dl_hint":         "The file is available to logged-in players only — you are logged in.",
		"dl_step4_h":      "Step 4. Launch",
		"dl_step4_pre":    "Run the launcher, enter the",
		"creds":           "email and password",
		"dl_step4_post":   " you registered on the portal — and you're in.",
		"dl_trouble_h":    "If you run into problems",
		"dl_trouble1":     "\"Wrong password\" — remember that the portal account and the game account are the same.",
		"dl_trouble2":     "For anything else, write to the server's Discord or the forum.",

		// Footer
		"footer": "Anocore — character self-service",

		// Stats page: filters
		"f_race":      "Race",
		"f_class":     "Class",
		"f_level":     "Level",
		"f_sort":      "Sort by",
		"all_races":   "All races",
		"all_classes": "All classes",
		"any_level":   "Any",
		"btn_show":    "Show",
		"show_bots":   "Show bots",

		// Sort options
		"sort_level": "Level",
		"sort_money": "Gold",
		"sort_time":  "Played time",
		"sort_kills": "Kills",
		"sort_honor": "Honor points",

		// Table headers
		"th_name":  "Name",
		"th_class": "Class",
		"th_level": "Lv.",
		"th_money": "Gold",
		"th_time":  "Played time",
		"th_kills": "Kills",
		"th_honor": "Honor",
		"th_slot":  "Slot",

		// Characters page
		"fix_btn":   "Fix",
		"fix_title": "Move to homebind",
		"no_chars":  "No characters yet — create your first one in game!",

		// Fix statuses
		"fix_ok":       "Character moved to its homebind.",
		"fix_online":   "Character is in game — log out of the world and try again.",
		"fix_notfound": "Character not found or does not belong to your account.",
		"fix_nohome":   "The character has no homebind (visit a tavern in game first).",
		"fix_error":    "Failed to move the character, details are in the log.",
		"chars_error":  "Failed to load the character list.",

		// Stats errors
		"stats_error": "Failed to load statistics (check the characters database name in config.go).",
		"no_results":  "No characters match these filters.",

		// Auth errors
		"err_email":             "The email address is invalid.",
		"err_pass_mismatch":     "Passwords do not match.",
		"err_pass_rules":        "Password must be %d to %d characters, without spaces or quotes.",
		"err_new_pass_mismatch": "New passwords do not match.",
		"err_new_pass_rules":    "The new password must be %d to %d characters, without spaces or quotes.",
		"err_db":                "Database error.",
		"err_email_exists":      "This email is already registered.",
		"err_soap":              "Failed to reach the game server: %s",
		"notice_created":        "Account created! %s",
		"notice_server":         "The game server replied: %s",
		"err_creds":             "Wrong email or password.",
		"err_locked":            "This account is locked on the game server.",
		"err_old_pass":          "The old password is incorrect.",
		"notice_pass_changed":   "Password changed. Use the new password to log in to the game. %s",

		// Misc
		"method_not_allowed": "method not allowed",

		// Time units
		"unit_day":  "d.",
		"unit_hour": "h.",
		"unit_min":  "m.",
	},
}

// tr — перевод строки: словарь языка, при отсутствии — русский фолбэк
func tr(lang, key string) string {
	if d, ok := messages[lang]; ok {
		if s, ok := d[key]; ok && s != "" {
			return s
		}
	}
	return messages["ru"][key]
}

// trf — перевод с подстановкой значений: trf(lang, "err_pass_rules", min, max)
func trf(lang, key string, args ...any) string {
	return fmt.Sprintf(tr(lang, key), args...)
}

// userLang — язык интерфейса: ?lang=... в URL (запоминается в куку),
// затем кука lang, по умолчанию русский.
func userLang(w http.ResponseWriter, r *http.Request) string {
	lang := r.URL.Query().Get("lang")
	switch lang {
	case "ru", "en":
		http.SetCookie(w, &http.Cookie{Name: "lang", Value: lang, Path: "/", MaxAge: 365 * 24 * 3600})
		return lang
	}
	if c, err := r.Cookie("lang"); err == nil {
		switch c.Value {
		case "ru", "en":
			return c.Value
		}
	}
	return "ru"
}
