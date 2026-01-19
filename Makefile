.PHONY: help build run test test-coverage migrate-up migrate-down migrate-status docker-up docker-down docker-logs lint clean

# Цвета для вывода
GREEN  := $(shell tput -Txterm setaf 2)
YELLOW := $(shell tput -Txterm setaf 3)
WHITE  := $(shell tput -Txterm setaf 7)
RESET  := $(shell tput -Txterm sgr0)

## Помощь
help:
	@echo '${YELLOW}Доступные команды:${RESET}'
	@echo ''
	@echo '${GREEN}Разработка:${RESET}'
	@echo '  ${WHITE}build${RESET}         - Собрать приложение'
	@echo '  ${WHITE}run${RESET}           - Запустить приложение'
	@echo '  ${WHITE}lint${RESET}          - Проверить код линтером'
	@echo ''
	@echo '${GREEN}Тестирование:${RESET}'
	@echo '  ${WHITE}test${RESET}          - Запустить все тесты'
	@echo '  ${WHITE}test-coverage${RESET} - Запустить тесты с покрытием'
	@echo ''
	@echo '${GREEN}Миграции:${RESET}'
	@echo '  ${WHITE}migrate-up${RESET}    - Применить миграции'
	@echo '  ${WHITE}migrate-down${RESET}  - Откатить последнюю миграцию'
	@echo '  ${WHITE}migrate-status${RESET}- Показать статус миграций'
	@echo ''
	@echo '${GREEN}Docker:${RESET}'
	@echo '  ${WHITE}docker-up${RESET}     - Запустить через Docker Compose'
	@echo '  ${WHITE}docker-down${RESET}   - Остановить Docker Compose'
	@echo '  ${WHITE}docker-logs${RESET}   - Показать логи контейнеров'
	@echo ''
	@echo '${GREEN}Утилиты:${RESET}'
	@echo '  ${WHITE}clean${RESET}         - Очистить временные файлы'

## Разработка
build:
	@echo "${GREEN}Сборка приложения...${RESET}"
	go build -o bin/chat-api ./cmd/server
	@echo "${GREEN}Готово!${RESET}"

run:
	@echo "${GREEN}Запуск приложения...${RESET}"
	go run ./cmd/server

lint:
	@echo "${GREEN}Проверка кода линтером...${RESET}"
	golangci-lint run

## Тестирование
test:
	@echo "${GREEN}Запуск тестов...${RESET}"
	go test ./... -v

test-coverage:
	@echo "${GREEN}Запуск тестов с покрытием...${RESET}"
	go test ./... -coverprofile=coverage.out
	go tool cover -html=coverage.out -o coverage.html
	@echo "${GREEN}Отчет покрытия создан: coverage.html${RESET}"

## Миграции
migrate-up:
	@echo "${GREEN}Применение миграций...${RESET}"
	goose -dir migrations postgres "host=localhost port=5433 user=chat_user password=chat_password dbname=chat_db sslmode=disable" up

migrate-down:
	@echo "${YELLOW}Откат последней миграции...${RESET}"
	goose -dir migrations postgres "host=localhost port=5433 user=chat_user password=chat_password dbname=chat_db sslmode=disable" down

migrate-status:
	@echo "${GREEN}Статус миграций:${RESET}"
	goose -dir migrations postgres "host=localhost port=5433 user=chat_user password=chat_password dbname=chat_db sslmode=disable" status

## Docker
docker-up:
	@echo "${GREEN}Запуск Docker Compose...${RESET}"
	docker-compose up --build

docker-down:
	@echo "${YELLOW}Остановка Docker Compose...${RESET}"
	docker-compose down

docker-logs:
	@echo "${GREEN}Просмотр логов...${RESET}"
	docker-compose logs -f

## Утилиты
clean:
	@echo "${YELLOW}Очистка временных файлов...${RESET}"
	rm -rf bin/
	rm -rf coverage.out coverage.html
	@echo "${GREEN}Готово!${RESET}"

## Создание новой миграции (ручная команда)
# Использование: make migrate-create name=create_users_table
migrate-create:
	@if [ -z "$(name)" ]; then \
		echo "${RED}Ошибка: укажите имя миграции${RESET}"; \
		echo "Пример: make migrate-create name=create_users_table"; \
		exit 1; \
	fi
	goose -dir migrations create $(name) sql
	@echo "${GREEN}Миграция создана${RESET}"