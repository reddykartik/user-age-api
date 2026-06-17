package services

import (
	"errors"
	"github.com/go-playground/validator/v10"
	"github.com/reddykartik/user-age-api/internal/models"
	"strings"
)

var validate = validator.New()

func ValidateRequest(req models.Request) error {
	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" {
		return errors.New("name cannot be empty")
	}
	return validate.Struct(req)
}
