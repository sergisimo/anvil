package usecase

import (
	"context"

	"github.com/sergisimo/anvil/query"
)

// --------------------------------------------------------------- Contract

type Deleter interface {
	Delete(context.Context, query.DeleteType, ...query.SrchOption) error
}
