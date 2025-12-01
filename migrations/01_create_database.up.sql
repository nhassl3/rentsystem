-- Сначала создаем таблицы, на которые ссылаются внешние ключи
CREATE TABLE IF NOT EXISTS fuel_types (
                                          id INTEGER PRIMARY KEY AUTOINCREMENT,
                                          name VARCHAR(9) NOT NULL
);

INSERT INTO fuel_types (name) VALUES ('diesel');
INSERT INTO fuel_types (name) VALUES ('petrol');
INSERT INTO fuel_types (name) VALUES ('electric');
INSERT INTO fuel_types (name) VALUES ('hybrid');

CREATE TABLE IF NOT EXISTS gearboxes (
                                         id INTEGER PRIMARY KEY AUTOINCREMENT,
                                         name VARCHAR(3) NOT NULL
);

INSERT INTO gearboxes (name) VALUES ('MT');
INSERT INTO gearboxes (name) VALUES ('AT');
INSERT INTO gearboxes (name) VALUES ('AMT');
INSERT INTO gearboxes (name) VALUES ('CVT');

CREATE TABLE IF NOT EXISTS drive_types (
                                           id INTEGER PRIMARY KEY AUTOINCREMENT,
                                           name VARCHAR(8) NOT NULL
);

INSERT INTO drive_types (name) VALUES ('FWD');
INSERT INTO drive_types (name) VALUES ('AWD');
INSERT INTO drive_types (name) VALUES ('RWD');
INSERT INTO drive_types (name) VALUES ('FOUR_WD');

CREATE TABLE IF NOT EXISTS engines (
                                       id INTEGER PRIMARY KEY AUTOINCREMENT,
                                       fuel_type INTEGER NOT NULL,
                                       volume REAL NOT NULL CHECK (volume >= 0.5 AND volume <= 6.7),
                                       power INTEGER NOT NULL CHECK (power >= 28 AND power <= 2300),
                                       torque INTEGER NOT NULL CHECK (torque >= 100 AND torque <= 1600),
                                       FOREIGN KEY (fuel_type) REFERENCES fuel_types(id) ON DELETE RESTRICT ON UPDATE CASCADE
);

CREATE TABLE IF NOT EXISTS transmissions (
                                             id INTEGER PRIMARY KEY AUTOINCREMENT,
                                             gearbox INTEGER NOT NULL,
                                             number_gears INTEGER NOT NULL CHECK (number_gears >= 2 AND number_gears <= 9),
                                             drive_type INTEGER NOT NULL,
                                             FOREIGN KEY (gearbox) REFERENCES gearboxes(id) ON DELETE RESTRICT ON UPDATE CASCADE,
                                             FOREIGN KEY (drive_type) REFERENCES drive_types(id) ON DELETE RESTRICT ON UPDATE CASCADE
);

CREATE TABLE IF NOT EXISTS dimensions (
                                          id INTEGER PRIMARY KEY AUTOINCREMENT,
                                          length INTEGER NOT NULL,
                                          width INTEGER NOT NULL,
                                          height INTEGER NOT NULL,
                                          weight REAL NOT NULL CHECK (weight >= 0.5 AND weight <= 3), -- Исправлено на REAL
                                          radius VARCHAR(3)
);

CREATE TABLE IF NOT EXISTS others_sets (
                                           id INTEGER PRIMARY KEY AUTOINCREMENT,
                                           fuel_consumption INTEGER NOT NULL CHECK (fuel_consumption >= 3 AND fuel_consumption <= 150),
                                           max_velocity INTEGER DEFAULT 80 CHECK (max_velocity >= 80 AND max_velocity <= 405),
                                           acceleration REAL DEFAULT 16 CHECK (acceleration >= 4),
                                           classification VARCHAR(1) NOT NULL
);

-- Теперь создаем основную таблицу cars
CREATE TABLE IF NOT EXISTS cars (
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

-- В этой таблице могут быть только автомобили, которые есть в наличии
CREATE TABLE IF NOT EXISTS rent_cars (
                                         id INTEGER PRIMARY KEY AUTOINCREMENT,
                                         car INTEGER NOT NULL,
                                         price REAL NOT NULL CHECK (price >= 150000),
                                         rent_price REAL NOT NULL CHECK (rent_price >= 1000),
                                         created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
                                         updated_at TIMESTAMP,
                                         FOREIGN KEY (car) REFERENCES cars(id) ON DELETE CASCADE ON UPDATE CASCADE
);

-- Создаем индексы для улучшения производительности
CREATE INDEX IF NOT EXISTS idx_cars_vin ON cars(VIN);
CREATE INDEX IF NOT EXISTS idx_cars_brand_model ON cars(brand, model);
CREATE INDEX IF NOT EXISTS idx_rent_cars_car ON rent_cars(car);