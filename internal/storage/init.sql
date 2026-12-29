-- Создание базы данных
CREATE DATABASE ecosim;

-- Подключение к созданной базе данных
\c ecosim;

-- Создание таблиц
CREATE TABLE IF NOT EXISTS countries (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL,
    gdp DECIMAL(15,2) DEFAULT 0,
    population INTEGER DEFAULT 0,
    pos_x DECIMAL(10,2) DEFAULT 0,
    pos_y DECIMAL(10,2) DEFAULT 0
);

CREATE TABLE IF NOT EXISTS resources (
    id VARCHAR(50) PRIMARY KEY,
    name VARCHAR(100) NOT NULL
);

CREATE TABLE IF NOT EXISTS country_resources (
    country_id VARCHAR(50) REFERENCES countries(id) ON DELETE CASCADE,
    resource_id VARCHAR(50) REFERENCES resources(id) ON DELETE CASCADE,
    price DECIMAL(10,2) DEFAULT 0,
    quantity DECIMAL(15,2) DEFAULT 0,
    PRIMARY KEY (country_id, resource_id)
);

-- Создание индексов для улучшения производительности
CREATE INDEX IF NOT EXISTS idx_country_resources_country_id ON country_resources(country_id);
CREATE INDEX IF NOT EXISTS idx_country_resources_resource_id ON country_resources(resource_id);

-- Вставка начальных данных (опционально)
INSERT INTO resources (id, name) VALUES 
    ('wheat', 'Пшеница'),
    ('iron', 'Железо'),
    ('coal', 'Уголь'),
    ('oil', 'Нефть'),
    ('gold', 'Золото')
ON CONFLICT (id) DO NOTHING;
