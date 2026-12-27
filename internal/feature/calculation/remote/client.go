package remote

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	pb "github.com/elijaharch/mentorship-task-golang/api/calculation/v1"
	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/domain"
	"github.com/nats-io/nats.go"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const requestTimeout = 5 * time.Second

type Client struct {
	nc     *nats.Conn
	reader pb.CalculationServiceClient
}

func NewClient(nc *nats.Conn, reader pb.CalculationServiceClient) *Client {
	return &Client{nc: nc, reader: reader}
}

func (c *Client) Create(ctx context.Context, input domain.Input) (domain.Calculation, error) {
	return c.send(ctx, command{Action: "create", Input: input})
}

func (c *Client) Update(ctx context.Context, id int64, input domain.Input) (domain.Calculation, error) {
	return c.send(ctx, command{Action: "update", ID: id, Input: input})
}

func (c *Client) Delete(ctx context.Context, id int64) error {
	_, err := c.send(ctx, command{Action: "delete", ID: id})
	return err
}

func (c *Client) send(ctx context.Context, cmd command) (domain.Calculation, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	cmd.Deadline, _ = ctx.Deadline()
	data, err := json.Marshal(cmd)
	if err != nil {
		return domain.Calculation{}, err
	}
	msg, err := c.nc.RequestWithContext(ctx, commandSubject, data)
	if err != nil {
		if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, nats.ErrTimeout) {
			return domain.Calculation{}, context.DeadlineExceeded
		}
		return domain.Calculation{}, fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	}

	var res reply
	if err := json.Unmarshal(msg.Data, &res); err != nil {
		return domain.Calculation{}, fmt.Errorf("decode command reply: %w", err)
	}
	if res.Error != "" {
		if err, ok := commandErrors[res.Error]; ok {
			return domain.Calculation{}, err
		}
		return domain.Calculation{}, fmt.Errorf("persistence command failed: %s", res.Error)
	}
	return res.Calculation, nil
}

func (c *Client) Get(ctx context.Context, id int64) (domain.Calculation, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	res, err := c.reader.GetCalculation(ctx, &pb.GetCalculationRequest{Id: id})
	if err != nil {
		return domain.Calculation{}, queryError(err)
	}
	return fromProto(res.Calculation), nil
}

func (c *Client) List(ctx context.Context, opts domain.ListOptions) ([]domain.Calculation, error) {
	ctx, cancel := context.WithTimeout(ctx, requestTimeout)
	defer cancel()

	res, err := c.reader.ListCalculations(ctx, &pb.ListCalculationsRequest{Limit: opts.Limit, Offset: opts.Offset})
	if err != nil {
		return nil, queryError(err)
	}
	items := make([]domain.Calculation, len(res.Items))
	for i, item := range res.Items {
		items[i] = fromProto(item)
	}
	return items, nil
}

func queryError(err error) error {
	switch status.Code(err) {
	case codes.NotFound:
		return domain.ErrNotFound
	case codes.DeadlineExceeded:
		return context.DeadlineExceeded
	case codes.Unavailable:
		return fmt.Errorf("%w: %w", domain.ErrUnavailable, err)
	default:
		return err
	}
}

func fromProto(c *pb.Calculation) domain.Calculation {
	return domain.Calculation{
		ID:        c.GetId(),
		A:         c.GetA(),
		B:         c.GetB(),
		Operation: domain.Operation(c.GetOperation()),
		Result:    c.GetResult(),
		CreatedAt: c.GetCreatedAt().AsTime(),
	}
}
