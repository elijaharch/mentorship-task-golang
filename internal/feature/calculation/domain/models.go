package domain

import "time"

type Operation string

const (
	OperationAdd      Operation = "+"
	OperationSubtract Operation = "-"
	OperationMultiply Operation = "*"
	OperationDivide   Operation = "/"
)

type Input struct {
	A         float64
	B         float64
	Operation Operation
}

type Calculation struct {
	ID        int64
	A         float64
	B         float64
	Operation Operation
	Result    float64
	CreatedAt time.Time
}

const MaxListLimit = 100

type ListOptions struct {
	Limit  int32
	Offset int32
}

func (o ListOptions) Valid() bool {
	return o.Limit > 0 && o.Limit <= MaxListLimit && o.Offset >= 0
}

func (o Operation) Valid() bool {
	switch o {
	case OperationAdd,
		OperationSubtract,
		OperationMultiply,
		OperationDivide:
		return true
	default:
		return false
	}
}
