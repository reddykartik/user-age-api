package repository

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/reddykartik/user-age-api/db/sqlc"
	"time"
)

type User struct {
	queries *db.Queries
}

func New(q *db.Queries) *User {
	return &User{queries: q}
}

func (r *User) CreateUser(
	ctx context.Context,
	name string,
	dob string,
) (db.User, error) {
	parsedDob, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return db.User{}, err
	}
	return r.queries.CreateUser(ctx, db.CreateUserParams{
		Name: name,
		Dob: pgtype.Date{
			Time:  parsedDob,
			Valid: true,
		},
	})
}

func (r *User) GetUser(
	ctx context.Context,
	id int32,
) (db.User, error) {
	return r.queries.GetUser(ctx, id)
}

func (r *User) UpdateUser(
	ctx context.Context,
	id int32,
	name string,
	dob string,
) (db.User, error) {
	parsedDob, err := time.Parse("2006-01-02", dob)
	if err != nil {
		return db.User{}, err
	}
	return r.queries.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: name,
		Dob: pgtype.Date{
			Time:  parsedDob,
			Valid: true,
		},
	})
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

func (r *User) ListUsers(ctx context.Context) ([]db.User, error) {
	return r.queries.ListUsers(ctx)
}
