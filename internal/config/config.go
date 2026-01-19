package config

import (
	"os"
	"strconv"
)

type Config struct {
	DBHost     string //Хост БД
	DBPort     string //Порт БД
	DBUser     string //Пользователь БД
	DBPassword string //Пароль БД
	DBName     string //Имя БД
	DBSSLMode  string //SSL режим
	AppPort    string //Порт приложения
	LogLevel   string //Уровень логирования
}

func Load() *Config { //Загрузка конфига из env
	return &Config{
		DBHost:     getEnv("DB_HOST", "localhost"),
		DBPort:     getEnv("DB_PORT", "5433"),
		DBUser:     getEnv("DB_USER", "chat_user"),
		DBPassword: getEnv("DB_PASSWORD", "chat_password"),
		DBName:     getEnv("DB_NAME", "chat_db"),
		DBSSLMode:  getEnv("DB_SSL_MODE", "disable"),
		AppPort:    getEnv("APP_PORT", "8080"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
	}
}

func getEnv(key, defaultValue string) string { //функция возращает значение env/значение по умолчанию
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return defaultValue
}

func (c *Config) GetDBPort() int { //Возвращает порт БД как число
	port, err := strconv.Atoi(c.DBPort)
	if err != nil {
		return 5433
	}
	return port
}
