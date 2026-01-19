-- +goose Up
-- Создаем таблицу сообщений
CREATE TABLE messages (
                          id SERIAL PRIMARY KEY,
                          chat_id INTEGER NOT NULL,
                          text TEXT NOT NULL,
                          created_at TIMESTAMP WITH TIME ZONE DEFAULT CURRENT_TIMESTAMP,

    -- Внешний ключ с каскадным удалением
                          CONSTRAINT fk_messages_chat
                              FOREIGN KEY(chat_id)
                                  REFERENCES chats(id)
                                  ON DELETE CASCADE
);

-- Индексы для оптимизации запросов
CREATE INDEX idx_messages_chat_id ON messages(chat_id);
CREATE INDEX idx_messages_created_at ON messages(created_at);

-- +goose Down
-- Удаляем таблицу при откате миграции
DROP TABLE IF EXISTS messages;