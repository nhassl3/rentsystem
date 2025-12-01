-- Создаем новую таблицу others_sets с полем car_year
CREATE TABLE IF NOT EXISTS others_sets_new (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    fuel_consumption INTEGER NOT NULL CHECK (fuel_consumption >= 3 AND fuel_consumption <= 150),
    max_velocity INTEGER DEFAULT 80 CHECK (max_velocity >= 80 AND max_velocity <= 405),
    acceleration REAL DEFAULT 16 CHECK (acceleration >= 4),
    classification VARCHAR(1) NOT NULL,
    car_year TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Переносим данные из старой таблицы others_sets в новую
INSERT INTO others_sets_new (id, fuel_consumption, max_velocity, acceleration, classification, car_year)
SELECT id, fuel_consumption, max_velocity, acceleration, classification, CURRENT_TIMESTAMP
FROM others_sets;

-- Удаляем старую таблицу others_sets
DROP TABLE others_sets;

-- Переименовываем новую таблицу в others_sets
ALTER TABLE others_sets_new RENAME TO others_sets;

-- Создаем новую таблицу cars с полем image_path
CREATE TABLE IF NOT EXISTS cars_new (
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
    image_path VARCHAR(255) DEFAULT 'https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcSvYniId7PQGLC9qieveCBQkL-_oxUKkci07ybGhGtySOPtpoXKBIP7x5Wb5VtsB1ZJklWYMLy66lpuQym28DNQdStgr3HAqAlAEqAU4g&s=10',
    FOREIGN KEY (engine) REFERENCES engines(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (transmission) REFERENCES transmissions(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (dimensions) REFERENCES dimensions(id) ON DELETE RESTRICT ON UPDATE CASCADE,
    FOREIGN KEY (others_sets) REFERENCES others_sets(id) ON DELETE RESTRICT ON UPDATE CASCADE
);

-- Переносим данные из старой таблицы cars в новую
-- В старой таблице нет поля image_path, поэтому используем значение по умолчанию напрямую
INSERT INTO cars_new (id, VIN, brand, model, engine, transmission, dimensions, others_sets, created_at, updated_at, image_path)
SELECT id, VIN, brand, model, engine, transmission, dimensions, others_sets, created_at, updated_at, 
       'https://encrypted-tbn0.gstatic.com/images?q=tbn:ANd9GcSvYniId7PQGLC9qieveCBQkL-_oxUKkci07ybGhGtySOPtpoXKBIP7x5Wb5VtsB1ZJklWYMLy66lpuQym28DNQdStgr3HAqAlAEqAU4g&s=10' AS image_path
FROM cars;

-- Удаляем старую таблицу cars
DROP TABLE cars;

-- Переименовываем новую таблицу в cars
ALTER TABLE cars_new RENAME TO cars;

-- Восстанавливаем индексы
CREATE INDEX IF NOT EXISTS idx_cars_vin ON cars(VIN);
CREATE INDEX IF NOT EXISTS idx_cars_brand_model ON cars(brand, model);
