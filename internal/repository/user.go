package repository

import (
	"context"
	"errors"
	db "github.com/reddykartik/user-age-api/db/sqlc"
)

type User struct {
	queries *db.Queries
}

func New(q *db.Queries) *User {
	return &User{queries: q}
}

func (r *User) CreateUser(
	ctx context.Context,
	params db.CreateUserParams,
) (db.User, error) {
	return r.queries.CreateUser(ctx, params)
}

func (r *User) GetUser(
	ctx context.Context,
	id int32,
) (db.User, error) {
	return r.queries.GetUser(ctx, id)
}

func (r *User) UpdateUser(
	ctx context.Context,
	params db.UpdateUserParams,
) (db.User, error) {
	return r.queries.UpdateUser(ctx, params)
}

func (r *User) DeleteUser(
	ctx context.Context,
	id int32,
) error {
	nrows, err := r.queries.DeleteUser(ctx, id)
	if err != nil {
		return err
	}

	if nrows == 0 {
		return errors.New("user not found")
	}

	return nil
}

func (r *User) ListUsers(
	ctx context.Context,
	offset int,
	limit int,
) ([]db.User, error) {
	return r.queries.ListUsers(
		ctx,
		db.ListUsersParams{
			Limit:  int32(limit),
			Offset: int32(offset),
		},
	)
}
