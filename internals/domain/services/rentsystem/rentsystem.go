package rentsystem

import (
	"context"
	"errors"
	"log/slog"

	"github.com/nhassl3/rentsystem/internals/domain/models"
	"github.com/nhassl3/rentsystem/internals/lib/logger/sl"
	"github.com/nhassl3/rentsystem/internals/lib/marshall"
	"github.com/nhassl3/rentsystem/internals/storage"
	rentv1 "github.com/nhassl3/rentsystem_api/generated/go/rentsystem"
)

const (
	opGet  = "domain.rentsystem.Get"
	opList = "domain.rentsystem.List"
)

var (
	ErrCarNotFound       = errors.New("car not found")
	ErrInvalidIdentifier = errors.New("invalid identifier")
)

type Getter interface {
	Get(ctx context.Context, carIdent any) (models.CarProp, error)
	List(ctx context.Context, offset, limit int64) ([]models.CarProp, error)
}

type DomainRentSystem struct {
	log *slog.Logger
	Getter
}

func NewDomainRentSystem(log *slog.Logger, Getter Getter) *DomainRentSystem {
	return &DomainRentSystem{
		log:    log,
		Getter: Getter,
	}
}

func (d *DomainRentSystem) Get(ctx context.Context, carIdent any) (car *rentv1.CarProp, err error) {
	log := d.log.With(slog.String("op", opGet))

	entityCarProp, err := d.Getter.Get(ctx, carIdent)
	if err != nil {
		if errors.Is(err, storage.ErrCarNotFound) {
			return nil, ErrCarNotFound
		} else if errors.Is(err, storage.ErrInvalidIdentifier) {
			return nil, ErrInvalidIdentifier
		}
		log.Error(opGet, sl.Err(err))

		return nil, sl.ErrUpLevel(opGet, err)
	}

	// Преобразуем CarProp модель в protobuf CarProp
	car = marshall.ConvertData(entityCarProp)

	// Обработка опциональных полей
	if entityCarProp.Car.Others.MaxVelocity != nil {
		car.Data.Others.MaxVelocity = entityCarProp.Car.Others.MaxVelocity
	}
	if entityCarProp.Car.Others.Acceleration != nil {
		car.Data.Others.Acceleration = entityCarProp.Car.Others.Acceleration
	}

	return car, nil
}

func (d *DomainRentSystem) List(ctx context.Context, offset, limit int64) (cars []*rentv1.CarProp, err error) {
	log := d.log.With(slog.String("op", opList))

	entityCarProps, err := d.Getter.List(ctx, offset, limit)
	if err != nil {
		if errors.Is(err, storage.ErrCarNotFound) {
			return nil, ErrCarNotFound
		}
		log.Error(opList, sl.Err(err))
		return nil, sl.ErrUpLevel(opList, err)
	}

	for _, entityCarProp := range entityCarProps {
		car := marshall.ConvertData(entityCarProp)

		// Обработка опциональных полей
		if entityCarProp.Car.Others.MaxVelocity != nil {
			car.Data.Others.MaxVelocity = entityCarProp.Car.Others.MaxVelocity
		}
		if entityCarProp.Car.Others.Acceleration != nil {
			car.Data.Others.Acceleration = entityCarProp.Car.Others.Acceleration
		}

		cars = append(cars, car)
	}

	return cars, nil
}
