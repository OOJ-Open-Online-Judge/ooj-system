package contestant

import (
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
	"golang.org/x/crypto/bcrypt"
)

type ContestantCreateRequest struct {
	Handle     *string `json:"handle"`
	Email      *string `json:"email"`
	Password   *string `json:"password"`
	Name       *string `json:"name"`
	Country    *string `json:"country"`
	City       *string `json:"city"`
	University *string `json:"university"`
}

var patternLettersNumbers *regexp.Regexp
var patternEmail *regexp.Regexp
var patternLetters *regexp.Regexp

func Init() {
	patternLettersNumbers = regexp.MustCompile(`^[A-Za-z0-9 ]+$`)
	patternEmail = regexp.MustCompile(`^.+@.+$`)
	patternLetters = regexp.MustCompile(`^[A-Za-z ]+$`)
}

func (c *ContestantCreateRequest) ToDomain() (*Contestant, error) {

	err := validation.ValidateStruct(c,
		validation.Field(&c.Handle, validation.NotNil, validation.Length(1, 255), validation.Match(patternLettersNumbers).Error("Should have only latin letters, numbers or spaces")),
		validation.Field(&c.Email, validation.NotNil, validation.Length(1, 255), validation.Match(patternEmail).Error("The email field should receive a valid email")),
		validation.Field(&c.Password, validation.NotNil, validation.Length(8, 255)),
		validation.Field(&c.Name, validation.NotNil, validation.Length(1, 255), validation.Match(patternLetters).Error("Only latin alphabet letters are accepted")),
	)

	if err != nil {
		return nil, err
	}

	hashedPassword, err := hashPassword(*c.Password)
	if err != nil {
		return nil, err
	}

	return &Contestant{
		Handle:        *c.Handle,
		Email:         *c.Email,
		Password:      hashedPassword,
		Name:          *c.Name,
		Country:       c.Country,
		City:          c.City,
		University:    c.University,
		Rating:        1500,
		EmailVerified: false,
	}, nil
}

func hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}
