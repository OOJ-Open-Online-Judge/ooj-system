package contestant

import (
	"context"

	"golang.org/x/crypto/bcrypt"
)

type IContestantRepository interface {
	Create(ctx context.Context, co *Contestant) error
}

type ContestantService struct {
	r IContestantRepository
}

func NewContestantService(r IContestantRepository) *ContestantService {
	return &ContestantService{r}
}

func (c *ContestantService) Create(ctx context.Context, co *Contestant) error {
	hash, err := HashPassword(co.Password)
	if err != nil {
		return err
	}
	co.Password = hash
	return c.r.Create(ctx, co)
}

func HashPassword(pass string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
