-- Удаляем таблицы в обратном порядке (сначала дочерние, потом родительские)
DROP TABLE IF EXISTS rent_cars;
DROP TABLE IF EXISTS cars;
DROP TABLE IF EXISTS others_sets;
DROP TABLE IF EXISTS dimensions;
DROP TABLE IF EXISTS transmissions;
DROP TABLE IF EXISTS engines;
DROP TABLE IF EXISTS drive_types;
DROP TABLE IF EXISTS gearboxes;
DROP TABLE IF EXISTS fuel_types;