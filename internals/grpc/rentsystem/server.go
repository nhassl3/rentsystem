package rentsystem

import (
	"context"
	"errors"

	rentv1 "github.com/nhassl3/rentsystem_api/generated/go/rentsystem"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

const (
	CarNotFound = "Car not found"
)

type RentSystem interface {
	Get(ctx context.Context, carIdent any) (car *rentv1.CarProp, err error)
	List(ctx context.Context, offset, limit int64) (cars []*rentv1.CarProp, err error)
}

type ServerAPI struct {
	rentv1.UnimplementedRentSystemServer
	rentSystem RentSystem
}

func Register(gRPCServer *grpc.Server, rentSystem RentSystem) {
	rentv1.RegisterRentSystemServer(gRPCServer, &ServerAPI{rentSystem: rentSystem})
}

func (api *ServerAPI) Get(ctx context.Context, in *rentv1.GetRequest) (*rentv1.GetResponse, error) {
	if err := in.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	var (
		car *rentv1.CarProp
		err error
	)

	switch v := in.GetIdentifier().(type) {
	case *rentv1.GetRequest_Id:
		car, err = api.rentSystem.Get(ctx, v.Id)
	case *rentv1.GetRequest_Name:
		car, err = api.rentSystem.Get(ctx, v.Name)
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, CarNotFound)
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &rentv1.GetResponse{Car: car}, nil
}

func (api *ServerAPI) List(ctx context.Context, in *rentv1.ListRequest) (*rentv1.ListResponse, error) {
	if err := in.Validate(); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}

	var (
		cars []*rentv1.CarProp
		err  error
	)

	if in.GetCategory() != 0 {
		cars, err = api.rentSystem.List(ctx, in.GetOffset(), in.GetLimit())
	} else {
		cars, err = api.rentSystem.List(ctx, in.GetOffset(), in.GetLimit())
	}

	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, CarNotFound)
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	return &rentv1.ListResponse{Cars: cars}, nil
}
