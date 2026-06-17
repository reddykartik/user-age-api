package services

import (
	"context"
	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/reddykartik/user-age-api/db/sqlc"
	"github.com/reddykartik/user-age-api/internal/models"
	"github.com/reddykartik/user-age-api/internal/repository"
)

type User struct {
	repo *repository.User
}

func New(r *repository.User) *User {
	return &User{repo: r}
}

func Response(
	user db.User,
	isAge bool,
) (models.Response, error) {
	res := models.Response{
		ID:   int(user.ID),
		Name: user.Name,
		DOB:  user.Dob.Time.Format("2006-01-02"),
	}
	if isAge {
		age := CalculateAge(user.Dob.Time)
		res.Age = &age
	}
	return res, nil
}

func (s *User) CreateUser(
	ctx context.Context,
	req models.Request,
) (models.Response, error) {
	err := ValidateRequest(req)
	if err != nil {
		return models.Response{}, err
	}
	dob, err := ParseDOB(req.DOB)
	if err != nil {
		return models.Response{}, err
	}
	user, err := s.repo.CreateUser(ctx, db.CreateUserParams{
		Name: req.Name,
		Dob: pgtype.Date{
			Time:  dob,
			Valid: true,
		},
	},
	)
	if err != nil {
		return models.Response{}, err
	}
	res, err := Response(user, false)
	if err != nil {
		return models.Response{}, err
	}
	return res, nil
}

func (s *User) GetUser(
	ctx context.Context,
	id int32,
) (models.Response, error) {
	user, err := s.repo.GetUser(ctx, id)
	if err != nil {
		return models.Response{}, err
	}
	res, err := Response(user, true)
	if err != nil {
		return models.Response{}, err
	}
	return res, nil
}

func (s *User) UpdateUser(
	ctx context.Context,
	id int32,
	req models.Request,
) (models.Response, error) {
	err := ValidateRequest(req)
	if err != nil {
		return models.Response{}, err
	}
	dob, err := ParseDOB(req.DOB)
	if err != nil {
		return models.Response{}, err
	}
	user, err := s.repo.UpdateUser(ctx, db.UpdateUserParams{
		ID:   id,
		Name: req.Name,
		Dob: pgtype.Date{
			Time:  dob,
			Valid: true,
		},
	},
	)
	if err != nil {
		return models.Response{}, err
	}
	res, err := Response(user, false)
	if err != nil {
		return models.Response{}, err
	}
	return res, nil
}

func (s *User) DeleteUser(
	ctx context.Context,
	id int32,
) error {
	return s.repo.DeleteUser(ctx, id)
}

func (s *User) ListUsers(
	ctx context.Context,
	page int,
	limit int,
) ([]models.Response, error) {
	offset := (page - 1) * limit
	users, err := s.repo.ListUsers(
		ctx,
		offset,
		limit,
	)
	if err != nil {
		return nil, err
	}

	res := make([]models.Response, 0, len(users))

	for _, user := range users {
		curr, err := Response(user, true)
		if err != nil {
			return nil, err
		}
		res = append(res, curr)
	}
	return res, nil
}
