package remote

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"time"

	"github.com/elijaharch/mentorship-task-golang/internal/feature/calculation/domain"
	"github.com/nats-io/nats.go"
)

const commandSubject = "calculations.v1.commands"

type command struct {
	Action   string       `json:"action"`
	ID       int64        `json:"id,omitempty"`
	Input    domain.Input `json:"input"`
	Deadline time.Time    `json:"deadline"`
}

type reply struct {
	Calculation domain.Calculation `json:"calculation,omitzero"`
	Error       string             `json:"error,omitempty"`
}

var commandErrors = map[string]error{
	"not_found":         domain.ErrNotFound,
	"invalid_operation": domain.ErrInvalidOperation,
	"division_by_zero":  domain.ErrDivisionByZero,
	"invalid_number":    domain.ErrInvalidNumber,
	"timeout":           context.DeadlineExceeded,
}

type Writer interface {
	Create(context.Context, domain.Input) (domain.Calculation, error)
	Update(context.Context, int64, domain.Input) (domain.Calculation, error)
	Delete(context.Context, int64) error
}

func Subscribe(nc *nats.Conn, writer Writer) error {
	_, err := nc.QueueSubscribe(commandSubject, "persistence", func(msg *nats.Msg) {
		if msg.Reply == "" {
			return
		}
		res := execute(writer, msg.Data)
		data, err := json.Marshal(res)
		if err != nil {
			slog.Error("encode command reply", "err", err)
			data = []byte(`{"error":"internal_error"}`)
		}
		if err := msg.Respond(data); err != nil {
			slog.Error("send command reply", "err", err)
		}
	})
	if err != nil {
		return err
	}
	return nc.FlushTimeout(requestTimeout)
}

func execute(writer Writer, data []byte) reply {
	var cmd command
	if err := json.Unmarshal(data, &cmd); err != nil || cmd.Deadline.IsZero() {
		return reply{Error: "invalid_command"}
	}

	// A command can wait behind another request in the NATS subscription.
	if time.Now().After(cmd.Deadline) {
		return reply{Error: "timeout"}
	}
	ctx, cancel := context.WithDeadline(context.Background(), cmd.Deadline)
	defer cancel()

	var calc domain.Calculation
	var err error
	switch cmd.Action {
	case "create":
		calc, err = writer.Create(ctx, cmd.Input)
	case "update":
		calc, err = writer.Update(ctx, cmd.ID, cmd.Input)
	case "delete":
		err = writer.Delete(ctx, cmd.ID)
	default:
		return reply{Error: "invalid_command"}
	}
	if err == nil {
		return reply{Calculation: calc}
	}
	for code, known := range commandErrors {
		if errors.Is(err, known) {
			return reply{Error: code}
		}
	}
	slog.Error("execute command", "action", cmd.Action, "err", err)
	return reply{Error: "internal_error"}
}
