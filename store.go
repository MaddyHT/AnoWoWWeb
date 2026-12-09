package main

import (
	"database/sql"
	"errors"
	"fmt"
	"log"
	"strings"

	_ "github.com/go-sql-driver/mysql"
)

var db *sql.DB

func mysqlDSN() string {
	return fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=true",
		cfg.MysqlUser, cfg.MysqlPass, cfg.MysqlHost, cfg.MysqlPort, cfg.MysqlDBName)
}

func initDB() error {
	var err error
	if db, err = sql.Open("mysql", mysqlDSN()); err != nil {
		return err
	}
	db.SetMaxOpenConns(4)
	return db.Ping()
}

// getAuthData — данные Battle.net-логина по email (поиск без учёта регистра).
func getAuthData(email string) (storedEmail string, srpVersion int, locked bool, salt, verifier []byte, err error) {
	var ver, lock int64
	row := db.QueryRow(
		`SELECT email, srp_version, is_locked, salt, verifier
		 FROM account WHERE UPPER(email) = UPPER(?)`, email)
	if err = row.Scan(&storedEmail, &ver, &lock, &salt, &verifier); err != nil {
		return "", 0, false, nil, nil, err
	}
	return storedEmail, int(ver), lock != 0, salt, verifier, nil
}

func emailExists(email string) (bool, error) {
	var n int
	err := db.QueryRow(
		`SELECT COUNT(*) FROM account WHERE UPPER(email) = UPPER(?)`, email).Scan(&n)
	return n > 0, err
}

type charRow struct {
	Name      string
	Race      string
	RaceIcon  string
	Class     string
	ClassIcon string
	Level     int
	Money     string
	Time      string
	Kills     int
	Honor     int
	Online    bool
	Slot      int
}

// ===== Справочники рас и классов (классика 1.12 + расы Forever) =====

var raceNamesRu = map[int]string{
	1: "Человек", 2: "Орк", 3: "Дворф", 4: "Ночной эльф",
	5: "Нежить", 6: "Таурен", 7: "Гном", 8: "Тролль",
	95: "Небеснорожденный из Высшего ордена (Альянс)",
	96: "Небеснорожденный из Ваятелей ветра (Орда)",
}

var raceNamesEn = map[int]string{
	1: "Human", 2: "Orc", 3: "Dwarf", 4: "Night Elf",
	5: "Undead", 6: "Tauren", 7: "Gnome", 8: "Troll",
	95: "Skyborne of the High Order (Alliance)",
	96: "Skyborne of the Windshapers (Horde)",
}

// Порядок рас в выпадающем списке (карта в Go не упорядочена)
var raceOrder = []int{1, 2, 3, 4, 5, 6, 7, 8, 95, 96}

var classNamesRu = map[int]string{
	1: "Воин", 2: "Паладин", 3: "Охотник", 4: "Разбойник",
	5: "Жрец", 7: "Шаман", 8: "Маг", 9: "Чернокнижник", 11: "Друид",
}

var classNamesEn = map[int]string{
	1: "Warrior", 2: "Paladin", 3: "Hunter", 4: "Rogue",
	5: "Priest", 7: "Shaman", 8: "Mage", 9: "Warlock", 11: "Druid",
}

// Выбор названия по языку страницы
func raceName(lang string, id int) string {
	if lang == "en" {
		if s := raceNamesEn[id]; s != "" {
			return s
		}
	}
	return raceNamesRu[id]
}

func className(lang string, id int) string {
	if lang == "en" {
		if s := classNamesEn[id]; s != "" {
			return s
		}
	}
	return classNamesRu[id]
}

// Старые имена — чтобы существующий код (stats.go и выборки) компилился без правок
var (
	raceNames  = raceNamesRu
	classNames = classNamesRu
)

// Имена иконок Wowhead: https://wow.zamimg.com/images/wow/icons/large/{имя}.jpg
var raceIcons = map[int]string{
	1:  "achievement_character_human_male",
	2:  "achievement_character_orc_male",
	3:  "achievement_character_dwarf_male",
	4:  "achievement_character_nightelf_male",
	5:  "achievement_character_undead_male",
	6:  "achievement_character_tauren_male",
	7:  "achievement_character_gnome_male",
	8:  "achievement_character_troll_male",
	95: "race_skyborne_male",
	96: "race_skyborne_female",
}

var classIcons = map[int]string{
	1: "class_warrior", 2: "class_paladin", 3: "class_hunter",
	4: "class_rogue", 5: "class_priest", 7: "class_shaman",
	8: "class_mage", 9: "class_warlock", 11: "class_druid",
}

// Полный URL иконки Wowhead (пустое имя — пустая строка)
func wowIconURL(name string) string {
	if name == "" {
		return ""
	}
	return "https://wow.zamimg.com/images/wow/icons/large/" + name + ".jpg"
}

type levelRange struct {
	min, max int
	label    string
}

// Диапазоны уровней кратно 10: 0–9, 10–19, ... 50–60
var levelRanges = []levelRange{
	{0, 9, "0–9"}, {10, 19, "10–19"}, {20, 29, "20–29"},
	{30, 39, "30–39"}, {40, 49, "40–49"}, {50, 60, "50–60"},
}

// Разрешённые сортировки — только эти, из формы приходят лишь ключи
var sortColumns = map[string]string{
	"level": "level DESC, name",
	"money": "money DESC, level DESC, name",
	"time":  "total_time DESC, level DESC, name",
	"kills": "total_kills DESC, level DESC, name",
	"honor": "honor DESC, level DESC, name",
}

// Имена таблиц с префиксом базы (имена из константы, SQL-инъекция исключена).
// character — зарезервированное слово MySQL, обязательны обратные апострофы.
func charTable() string {
	return fmt.Sprintf("`%s`.`character`", cfg.MysqlDBChar)
}

func charHonorTable() string {
	return fmt.Sprintf("`%s`.`char_honor`", cfg.MysqlDBChar)
}

func gameAccountTable() string {
	return fmt.Sprintf("`%s`.`game_account`", cfg.MysqlDBAuth)
}

// getTopCharacters — таблица статистики с фильтрами и сортировкой.
// showBots: показывать ли персонажей ботовских аккаунтов (RNDBOT%).
func getTopCharacters(lang, race, class, level, sort string, showBots bool) ([]charRow, error) {
	sortBy, ok := sortColumns[sort]
	if !ok {
		sortBy = sortColumns["level"]
	}

	where := []string{"c.deleted_at IS NULL"} // удалённых персонажей не показываем

	// Персонажи ботов (аккаунты RNDBOT%) по умолчанию скрыты
	if !showBots {
		where = append(where, fmt.Sprintf(
			"c.game_account_id NOT IN (SELECT id FROM %s WHERE username LIKE 'RNDBOT%%')",
			gameAccountTable()))
	}

	var args []any

	if race != "" {
		where = append(where, "c.race = ?")
		args = append(args, race)
	}
	if class != "" {
		where = append(where, "c.class = ?")
		args = append(args, class)
	}
	for _, lr := range levelRanges {
		if level == lr.label {
			where = append(where, "c.level BETWEEN ? AND ?")
			args = append(args, lr.min, lr.max)
			break
		}
	}

	query := fmt.Sprintf(
		`SELECT c.name, c.race, c.class, c.level, c.money, c.total_time,
		        COALESCE(h.total_kills, 0), COALESCE(h.honor, 0), c.is_online
		 FROM %s c
		 LEFT JOIN %s h ON h.character_guid = c.guid
		 WHERE %s
		 ORDER BY %s
		 LIMIT 20`,
		charTable(), charHonorTable(), strings.Join(where, " AND "), sortBy)

	rows, err := db.Query(query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []charRow
	for rows.Next() {
		var name string
		var rID, cID, lvl, money, timeSec, kills, honor, online int
		if err := rows.Scan(&name, &rID, &cID, &lvl, &money, &timeSec, &kills, &honor, &online); err != nil {
			return nil, err
		}
		out = append(out, charRow{
			Name:      name,
			Race:      raceName(lang, rID),
			RaceIcon:  wowIconURL(raceIcons[rID]),
			Class:     className(lang, cID),
			ClassIcon: wowIconURL(classIcons[cID]),
			Level:     lvl,
			Money:     fmtMoney(money),
			Time:      fmtTime(lang, timeSec),
			Kills:     kills,
			Honor:     honor,
			Online:    online != 0,
		})
	}
	return out, rows.Err()
}

// getUserCharacters — персонажи вошедшего пользователя.
// Связка: character.game_account_id → auth.game_account.id → auth.game_account.account_id → account.id
func getUserCharacters(email, lang string) ([]charRow, error) {
	query := fmt.Sprintf(
		`SELECT c.name, c.race, c.class, c.level, c.money, c.total_time,
		        c.is_online, c.slot
		 FROM %s c
		 JOIN `+"`"+cfg.MysqlDBAuth+"`"+`.game_account g ON g.id = c.game_account_id
		 JOIN `+"`"+cfg.MysqlDBAuth+"`"+`.account a ON a.id = g.account_id
		 WHERE UPPER(a.email) = UPPER(?) AND c.deleted_at IS NULL
		 ORDER BY c.slot`,
		charTable())

	rows, err := db.Query(query, email)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []charRow
	for rows.Next() {
		var name string
		var rID, cID, lvl, money, timeSec, online, slot int
		if err := rows.Scan(&name, &rID, &cID, &lvl, &money, &timeSec, &online, &slot); err != nil {
			return nil, err
		}
		out = append(out, charRow{
			Name:      name,
			Race:      raceName(lang, rID),
			RaceIcon:  wowIconURL(raceIcons[rID]),
			Class:     className(lang, cID),
			ClassIcon: wowIconURL(classIcons[cID]),
			Level:     lvl,
			Money:     fmtMoney(money),
			Time:      fmtTime(lang, timeSec),
			Online:    online != 0,
			Slot:      slot,
		})
	}
	return out, rows.Err()
}

// fmtMoney — медяки: 679774 → "67 g. 97 s. 74 c."
func fmtMoney(money int) string {
	g := money / 10000
	s := (money % 10000) / 100
	c := money % 100
	switch {
	case g > 0:
		return fmt.Sprintf("%d g. %02d s. %02d c.", g, s, c)
	case s > 0:
		return fmt.Sprintf("%d s. %02d c.", s, c)
	default:
		return fmt.Sprintf("%d c.", c)
	}
}

// fmtTime — секунды онлайн-времени с единицами на языке страницы
func fmtTime(lang string, total int) string {
	d := total / 86400
	h := (total % 86400) / 3600
	m := (total % 3600) / 60
	switch {
	case d > 0:
		return fmt.Sprintf("%d %s %02d %s %02d %s",
			d, tr(lang, "unit_day"), h, tr(lang, "unit_hour"), m, tr(lang, "unit_min"))
	case h > 0:
		return fmt.Sprintf("%d %s %02d %s",
			h, tr(lang, "unit_hour"), m, tr(lang, "unit_min"))
	default:
		return fmt.Sprintf("%d %s", m, tr(lang, "unit_min"))
	}
}

var (
	errNotOwner   = errors.New("персонаж не найден или не принадлежит аккаунту")
	errOnline     = errors.New("персонаж в игре")
	errNoHomebind = errors.New("нет точки привязки")
)

// fixCharacter — перемещает офлайн-персонажа владельца к его точке привязки
// и, если персонаж мёртв, воскрешает его.
func fixCharacter(email, name string) error {
	var guid, online, health, playerFlags int
	err := db.QueryRow(fmt.Sprintf(
		`SELECT c.guid, c.is_online, c.health, c.player_flags
		 FROM %s c
		 JOIN `+"`"+cfg.MysqlDBAuth+"`"+`.game_account g ON g.id = c.game_account_id
		 JOIN `+"`"+cfg.MysqlDBAuth+"`"+`.account a ON a.id = g.account_id
		 WHERE UPPER(a.email) = UPPER(?) AND c.name = ? AND c.deleted_at IS NULL`,
		charTable()), email, name).Scan(&guid, &online, &health, &playerFlags)

	if err == sql.ErrNoRows {
		return errNotOwner
	}
	if err != nil {
		return err
	}
	if online != 0 {
		return errOnline
	}

	// Точка привязки персонажа (таверна, бинд-точка)
	var mapID int
	var x, y, z float64
	err = db.QueryRow(
		`SELECT map_id, pos_x, pos_y, pos_z
		 FROM `+"`"+cfg.MysqlDBChar+"`"+`.char_homebind WHERE character_guid = ?`, guid).
		Scan(&mapID, &x, &y, &z)
	if err == sql.ErrNoRows {
		return errNoHomebind
	}
	if err != nil {
		return err
	}

	if _, err = db.Exec(
		`UPDATE `+"`"+cfg.MysqlDBChar+"`"+`.char_position
		 SET map_id = ?, position_x = ?, position_y = ?, position_z = ?
		 WHERE character_guid = ?`,
		mapID, x, y, z, guid); err != nil {
		return err
	}

	// Если мёртв — воскрешаем: сначала через ядро (SOAP), иначе напрямую в базе
	// Воскрешение: сначала через ядро (SOAP), иначе напрямую в базе
	if health <= 1 || playerFlags&16 != 0 {
		revived := false
		if cfg.SoapEnabled {
			out, err := soapCommand(fmt.Sprintf(".player revive %s", name))
			if err == nil {
				log.Println("fix: revive via SOAP:", out)
				// ядро может ответить «успехом» и ничего не сделать — проверяем фактом
				var h2, f2 int
				if qErr := db.QueryRow(fmt.Sprintf(
					`SELECT health, player_flags FROM %s WHERE guid = ?`, charTable()), guid).
					Scan(&h2, &f2); qErr == nil {
					revived = h2 > 1 && f2&16 == 0
				}
			} else {
				log.Println("fix: SOAP недоступен, воскрешаем через базу:", err)
			}
		}
		if !revived {
			if _, err = db.Exec(
				`DELETE FROM `+"`"+cfg.MysqlDBChar+"`"+`.char_aura
				 WHERE character_guid = ? AND spell = 8326`, guid); err != nil {
				return err
			}
			if _, err = db.Exec(
				`UPDATE `+"`"+cfg.MysqlDBChar+"`"+`.character
				 SET health = ?, player_flags = player_flags & ~16
				 WHERE guid = ?`,
				50*lvlHint(guid), guid); err != nil {
				return err
			}
		}
	}
	return nil

}

// lvlHint — уровень персонажа, чтобы не дать мёртвому нулевое здоровье
func lvlHint(guid int) int {
	var lvl int
	if err := db.QueryRow(
		fmt.Sprintf(`SELECT level FROM %s WHERE guid = ?`, charTable()), guid).Scan(&lvl); err != nil || lvl < 1 {
		return 1
	}
	return lvl
}
