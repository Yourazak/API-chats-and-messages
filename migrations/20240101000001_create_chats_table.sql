-- +goose Up
-- Создаем таблицу чатов
CREATE TABLE chats (
                       id SERIAL PRIMARY KEY,
                       title VARCHAR(200) NOT NULL,
                       created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP
);

-- Создаем индекс для оптимизации запросов по дате создания
CREATE INDEX idx_chats_created_at ON chats(created_at);

-- +goose Down
-- Удаляем таблицу при откате миграции
DROP TABLE IF EXISTS chats;