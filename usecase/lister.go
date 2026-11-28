package usecase

import (
	"context"

	"github.com/sergisimo/anvil/query"
	"github.com/sergisimo/anvil/resource"
)

// --------------------------------------------------------------- Contract

type Lister[R resource.Resource] interface {
	List(context.Context, ...query.SrchOption) (resource.List[R], error)
}
