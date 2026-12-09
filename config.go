package main

import (
	"encoding/json"
	"log"
	"os"
)

type Config struct {
	ListenAddr    string `json:"listen_addr"`
	SessionSecret string `json:"session_secret"`

	MysqlUser   string `json:"mysql_user"`
	MysqlPass   string `json:"mysql_pass"`
	MysqlHost   string `json:"mysql_host"`
	MysqlPort   string `json:"mysql_port"`
	MysqlDBAuth string `json:"mysql_db_auth"`
	MysqlDBChar string `json:"mysql_db_char"`
	MysqlDBName string `json:"mysql_DB_Name"`

	SoapEnabled bool   `json:"soap_enabled"`
	SoapHost    string `json:"soap_host"`
	SoapPort    string `json:"soap_port"`
	SoapUser    string `json:"soap_user"`
	SoapPass    string `json:"soap_pass"`

	MinPassLen int `json:"min_pass_len"`
	MaxPassLen int `json:"max_pass_len"`
}

var cfg Config

func loadConfig(path string) {
	data, err := os.ReadFile(path)
	if err != nil {
		log.Fatalf("Не удалось прочитать %s: %v", path, err)
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		log.Fatalf("Ошибка разбора %s: %v", path, err)
	}

	// Проверка обязательных полей, чтобы не ловить загадочные ошибки дальше
	if cfg.SessionSecret == "" || len(cfg.SessionSecret) < 32 {
		log.Fatal("config: session_secret должен быть длинной случайной строкой от 32 символов")
	}
	if cfg.SoapEnabled && (cfg.SoapUser == "" || cfg.SoapPass == "") {
		log.Fatal("config: soap включён, но не заданы soap_user/soap_pass")
	}
}

// Команды ядра оставим в коде — это не настройки, а синтаксис сборки ядра
const (
	cmdCreateLogin  = "account login create %s %s"
	cmdSetLoginPass = "account login set password %s %s"
)
