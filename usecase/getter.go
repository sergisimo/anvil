package usecase

import (
	"context"

	"github.com/sergisimo/anvil/query"
	"github.com/sergisimo/anvil/resource"
)

// --------------------------------------------------------------- Contract

type Getter[R resource.Resource] interface {
	Get(context.Context, ...query.SrchOption) (R, error)
}
