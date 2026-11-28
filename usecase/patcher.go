package usecase

import (
	"context"

	"github.com/sergisimo/anvil/query"
)

// --------------------------------------------------------------- Contract

type Patcher[R any] interface {
	Patch(context.Context, ...query.PatchOption) (R, error)
}
