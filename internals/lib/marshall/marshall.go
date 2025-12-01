package marshall

import (
	"github.com/nhassl3/rentsystem/internals/domain/models"
	rentv1 "github.com/nhassl3/rentsystem_api/generated/go/rentsystem"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func ConvertData(in models.CarProp) *rentv1.CarProp {
	// Конвертируем время из БД в protobuf Timestamp
	carYearTimestamp := timestamppb.New(in.Car.Others.CarYear)

	return &rentv1.CarProp{
		Price:     in.Price,
		RentPrice: in.RentPrice,
		Data: &rentv1.CarData{
			VIN:       in.Car.VIN,
			Brand:     in.Car.BrandCar,
			Model:     in.Car.ModelCar,
			ImagePath: in.Car.ImagePath,
			Engine: &rentv1.Engine{
				FuelType: rentv1.FuelTypes(in.Car.Engine.FuelType),
				Volume:   in.Car.Engine.Volume,
				Power:    in.Car.Engine.Power,
				Torque:   in.Car.Engine.Torque,
			},
			Transmission: &rentv1.Transmission{
				Gearbox:     rentv1.Gearbox(in.Car.Transmission.Gearbox),
				NumberGears: in.Car.Transmission.NumberGears,
				DriveType:   rentv1.DriveType(in.Car.Transmission.DriveType),
			},
			Dimensions: &rentv1.Dimensions{
				Length: in.Car.Dimensions.Length,
				Width:  in.Car.Dimensions.Width,
				Height: in.Car.Dimensions.Height,
				Weight: in.Car.Dimensions.Weight,
				Radius: in.Car.Dimensions.Radius,
			},
			Others: &rentv1.OtherSets{
				FuelConsumption: in.Car.Others.FuelConsumption,
				Classification:  in.Car.Others.Classification,
				CarYear:         carYearTimestamp,
			},
		},
	}
}
