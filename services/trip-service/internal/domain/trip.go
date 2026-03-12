package domain

import (
	"context"
	tripTypes "ride-sharing/services/trip-service/pkg/types"
	"ride-sharing/shared/types"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type (

	// TripModel defines a trip
	TripModel struct {
		ID       primitive.ObjectID
		UserID   string
		Status   string
		RideFare *RideFareModel
	}

	// TripRepository defines a trip repository interface
	TripRepository interface {
		CreateTrip(ctx context.Context, trip *TripModel) (*TripModel, error)
	}

	// TripService defines a trip serivce interface
	TripService interface {
		CreateTrip(ctx context.Context, fare *RideFareModel) (*TripModel, error)
		GetRoute(ctx context.Context, pickup, destination *types.Coordinate) (*tripTypes.OsrmApiResponse, error)
	}
)
