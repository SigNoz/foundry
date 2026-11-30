package nomadtooler

import (
	"context"

	root "github.com/signoz/foundry/internal/tooler"
)

var _ root.Tooler = (*nomadTooler)(nil)

type nomadTooler struct{}

func New() *nomadTooler {
	return &nomadTooler{}
}

func (t *nomadTooler) Name() string {
	return "nomad"
}

func (t *nomadTooler) Gauge(ctx context.Context) error {
	return root.ExecChecker(ctx, "nomad")
}

func (t *nomadTooler) Install(ctx context.Context) error {
	return nil
}
