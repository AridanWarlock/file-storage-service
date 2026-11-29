package remove

import "context"

type Postgres interface {
	ScheduleFileRemovals(ctx context.Context, ids []int64) ([]int64, error)
}

type usecase struct {
	postgres Postgres
}

func New(postgres Postgres) Usecase { return &usecase{postgres: postgres} }

func (u *usecase) DeleteFiles(ctx context.Context, in Input) ([]int64, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return u.postgres.ScheduleFileRemovals(ctx, in.IDs)
}
