package remote

import (
	"context"
	"errors"
	"log/slog"

	pb "github.com/elijaharch/mentorship-task-golang/api/calculation/v1"
	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/domain"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type Reader interface {
	List(context.Context, domain.ListOptions) ([]domain.Calculation, error)
	Get(context.Context, int64) (domain.Calculation, error)
}

type QueryServer struct {
	pb.UnimplementedCalculationServiceServer
	Reader Reader
}

func (s *QueryServer) GetCalculation(ctx context.Context, req *pb.GetCalculationRequest) (*pb.GetCalculationResponse, error) {
	if req.GetId() <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid calculation id")
	}

	calc, err := s.Reader.Get(ctx, req.Id)
	if err != nil {
		return nil, queryStatus(ctx, err)
	}
	return &pb.GetCalculationResponse{Calculation: toProto(calc)}, nil
}

func (s *QueryServer) ListCalculations(ctx context.Context, req *pb.ListCalculationsRequest) (*pb.ListCalculationsResponse, error) {
	opts := domain.ListOptions{Limit: req.GetLimit(), Offset: req.GetOffset()}
	if !opts.Valid() {
		return nil, status.Error(codes.InvalidArgument, "invalid pagination")
	}
	calcs, err := s.Reader.List(ctx, opts)
	if err != nil {
		return nil, queryStatus(ctx, err)
	}
	items := make([]*pb.Calculation, len(calcs))
	for i, calc := range calcs {
		items[i] = toProto(calc)
	}
	return &pb.ListCalculationsResponse{Items: items}, nil
}

func queryStatus(ctx context.Context, err error) error {
	if errors.Is(err, domain.ErrNotFound) {
		return status.Error(codes.NotFound, domain.ErrNotFound.Error())
	}
	if ctx.Err() != nil {
		return status.FromContextError(ctx.Err()).Err()
	}
	slog.ErrorContext(ctx, "query calculations", "err", err)
	return status.Error(codes.Internal, "query failed")
}

func toProto(calc domain.Calculation) *pb.Calculation {
	return &pb.Calculation{
		Id:        calc.ID,
		A:         calc.A,
		B:         calc.B,
		Operation: string(calc.Operation),
		Result:    calc.Result,
		CreatedAt: timestamppb.New(calc.CreatedAt),
	}
}
