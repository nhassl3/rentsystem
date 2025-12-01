-- Откат миграции: возвращаем таблицы к исходному состоянию без новых полей

-- Создаем старую таблицу others_sets без поля car_year
CREATE TABLE IF NOT EXISTS others_sets_old (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    fuel_consumption INTEGER NOT NULL CHECK (fuel_consumption >= 3 AND fuel_consumption <= 150),
    max_velocity INTEGER DEFAULT 80 CHECK (max_velocity >= 80 AND max_velocity <= 405),
    acceleration REAL DEFAULT 16 CHECK (acceleration >= 4),
    classification VARCHAR(1) NOT NULL
);

-- Переносим данные из новой таблицы others_sets в старую (без car_year)
INSERT INTO others_sets_old (id, fuel_consumption, max_velocity, acceleration, classification)
SELECT id, fuel_consumption, max_velocity, acceleration, classification
FROM others_sets;

-- Удаляем новую таблицу others_sets
DROP TABLE others_sets;

-- Переименовываем старую таблицу в others_sets
ALTER TABLE others_sets_old RENAME TO others_sets;

-- Создаем старую таблицу cars без поля image_path
CREATE TABLE IF NOT EXISTS cars_old (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    VIN VARCHAR(17) UNIQUE,
    brand VARCHAR(54),
    model VARCHAR(64),
    engine INTEGER,
    transmission INTEGER,
    dimensions INTEGER,
    others_sets INTEGER,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP,
    FOREIGN KEY (engine) REFERENCES engines(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (transmission) REFERENCES transmissions(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (dimensions) REFERENCES dimensions(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (others_sets) REFERENCES others_sets(id) ON DELETE RESTRICT ON UPDATE CASCADE
);

-- Переносим данные из новой таблицы cars в старую (без image_path)
INSERT INTO cars_old (id, VIN, brand, model, engine, transmission, dimensions, others_sets, created_at, updated_at)
SELECT id, VIN, brand, model, engine, transmission, dimensions, others_sets, created_at, updated_at
FROM cars;

-- Удаляем новую таблицу cars
DROP TABLE cars;

-- Переименовываем старую таблицу в cars
ALTER TABLE cars_old RENAME TO cars;

-- Восстанавливаем индексы
CREATE INDEX IF NOT EXISTS idx_cars_vin ON cars(VIN);
CREATE INDEX IF NOT EXISTS idx_cars_brand_model ON cars(brand, model);
