package grpc

import (
	"context"
	"time"
	"strconv"
	"google.golang.org/protobuf/types/known/timestamppb"
	"github.com/Rtran04/metropulse/internal/database"
	pb "github.com/Rtran04/metropulse/proto"
)

type Server struct {
	pb.UnimplementedMetroPulseServiceServer
	db *database.DB
}

func NewServer(db *database.DB) *Server {
	return &Server{
		db: db,
	}
}

func (s *Server) GetPredictions(ctx context.Context, req *pb.GetPredictionsRequest) (*pb.GetPredictionsResponse, error) {
	hours := req.Hours
	if hours == 0 {
		hours = 1
	}

	limit := req.Limit
	if limit == 0 {
		limit = 100
	}

	opts := database.QueryOptions{
		Line:         req.Line,
		LocationCode: req.Station,
		StartTime:    time.Now().Add(-time.Duration(hours) * time.Hour),
		EndTime:      time.Now(),
		Limit:        int(limit),
	}

	predictions, err := s.db.GetPredictions(opts)
	if err != nil {
		return nil, err
	}

	pbTrains := make([]*pb.Train, len(predictions))
	for i, p := range predictions {
		pbTrains[i] = &pb.Train{
			Car:             strconv.Itoa(p.CarCount),
			Destination:     p.Destination,
			DestinationCode: p.DestinationCode,
			DestinationName: p.DestinationName,
			Group:           p.TrainGroup,
			Line:            p.Line,
			LocationCode:    p.LocationCode,
			LocationName:    p.LocationName,
			Min:             p.MinutesAway,
		}
	}

	return &pb.GetPredictionsResponse{
		Count:       int32(len(predictions)),
		Predictions: pbTrains,
		FetchedAt:   timestamppb.Now(),
	}, nil
}

func (s *Server) GetStats(ctx context.Context, req *pb.GetStatsRequest) (*pb.GetStatsResponse, error) {
	hours := req.Hours
	if hours == 0 {
		hours = 24
	}

	since := time.Now().Add(-time.Duration(hours) * time.Hour)
	stats, err := s.db.GetLineStats(req.Line, since)
	if err != nil {
		return nil, err
	}

	return &pb.GetStatsResponse{
		Line:             req.Line,
		TotalPredictions: int32(stats["total_predictions"].(int)),
		AvgWaitMinutes:   stats["avg_wait_minutes"].(float64),
		UniqueStations:   int32(stats["unique_stations"].(int)),
		CalculatedAt:     timestamppb.Now(),
	}, nil
}

func (s *Server) HealthCheck(ctx context.Context, req *pb.HealthCheckRequest) (*pb.HealthCheckResponse, error) {
	return &pb.HealthCheckResponse{
		Status:    "healthy",
		Timestamp: timestamppb.Now(),
	}, nil
}