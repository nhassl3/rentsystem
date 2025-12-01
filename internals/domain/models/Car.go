package models

import (
	"time"
)

// Car представляет основную модель автомобиля
type Car struct {
	ID uint `gorm:"primaryKey"`

	VIN       string `gorm:"type:varchar(17);uniqueIndex;not null"`
	BrandCar  string `gorm:"column:brand;type:varchar(54);not null"`
	ModelCar  string `gorm:"column:model;type:varchar(64);not null"` // Явно указываем имя колонки
	ImagePath string `gorm:"column:image_path;type:varchar(255)"`

	// Связи с вложенными структурами
	EngineID uint   `gorm:"column:engine;not null;uniqueIndex"`
	Engine   Engine `gorm:"foreignKey:EngineID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	TransmissionID uint         `gorm:"column:transmission;not null;uniqueIndex"`
	Transmission   Transmission `gorm:"foreignKey:TransmissionID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	DimensionsID uint       `gorm:"column:dimensions;not null;uniqueIndex"`
	Dimensions   Dimensions `gorm:"foreignKey:DimensionsID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`

	OthersID uint      `gorm:"column:others_sets;not null;uniqueIndex"`
	Others   OtherSets `gorm:"foreignKey:OthersID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:RESTRICT"`
}

func (Car) TableName() string {
	return "cars"
}

// CarProp представляет автомобиль в прокате (с ценами)
type CarProp struct {
	ID uint `gorm:"primaryKey"`

	CarID uint `gorm:"column:car;not null;uniqueIndex"`
	Car   Car  `gorm:"foreignKey:CarID;references:ID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE"`

	Price     float32 `gorm:"type:real;not null;check:price >= 150000"`
	RentPrice float32 `gorm:"column:rent_price;type:real;not null;check:rent_price >= 1000"`
}

// TableName указывает имя таблицы для CarProp
func (CarProp) TableName() string {
	return "rent_cars"
}

// Engine представляет двигатель автомобиля
type Engine struct {
	ID       uint    `gorm:"primaryKey"`
	FuelType int32   `gorm:"type:integer;not null"` // 1=DIESEL, 2=PETROL, 3=ELECTRIC, 4=HYBRID
	Volume   float32 `gorm:"type:real;not null;check:volume >= 0.5 AND volume <= 6.7"`
	Power    int64   `gorm:"type:integer;not null;check:power >= 28 AND power <= 2300"`
	Torque   int64   `gorm:"type:integer;not null;check:torque >= 100 AND torque <= 1600"`
}

// Transmission представляет трансмиссию автомобиля
type Transmission struct {
	ID          uint  `gorm:"primaryKey"`
	Gearbox     int32 `gorm:"type:integer;not null"` // 1=MT, 2=AT, 3=AMT, 4=CVT
	NumberGears int64 `gorm:"type:integer;not null;check:number_gears >= 2 AND number_gears <= 9"`
	DriveType   int32 `gorm:"type:integer;not null"` // 1=FWD, 2=AWD, 3=RWD, 4=FOUR_WD
}

// Dimensions представляет габариты автомобиля
type Dimensions struct {
	ID     uint    `gorm:"primaryKey"`
	Length float32 `gorm:"type:real;not null"`
	Width  float32 `gorm:"type:real;not null"`
	Height float32 `gorm:"type:real;not null"`
	Weight float32 `gorm:"type:real;not null;check:weight >= 0.5 AND weight <= 3"`
	Radius string  `gorm:"type:varchar(3);not null"`
}

// OtherSets представляет дополнительные характеристики автомобиля
type OtherSets struct {
	ID              uint      `gorm:"primaryKey"`
	FuelConsumption int64     `gorm:"type:integer;not null;check:fuel_consumption >= 3 AND fuel_consumption <= 150"`
	MaxVelocity     *int64    `gorm:"type:integer;default:80;check:max_velocity >= 80 AND max_velocity <= 405"`
	Acceleration    *float32  `gorm:"type:real;default:16;check:acceleration >= 4"`
	Classification  string    `gorm:"type:varchar(1);not null"`
	CarYear         time.Time `gorm:"column:car_year;type:timestamp;default:CURRENT_TIMESTAMP"` // Год выпуска автомобиля
}

// TableName указывает имя таблицы для OtherSets
func (OtherSets) TableName() string {
	return "others_sets"
}
