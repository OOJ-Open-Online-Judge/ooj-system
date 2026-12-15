package contestantskilllevel

import (
	"encoding/json"
	"regexp"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

type ContestantSkillLevel struct {
	Id               *uint8  `json:"id"`
	DisplayName      *string `json:"display_name"`
	RatingLowerBound *int16  `json:"rating_lower_bound"`
	Red              *uint8  `json:"red"`
	Green            *uint8  `json:"green"`
	Blue             *uint8  `json:"blue"`
}

// id optional, all the other fields not
func (c *ContestantSkillLevel) Validate() error {
	return validation.ValidateStruct(c,
		validation.Field(&c.DisplayName, validation.NotNil, validation.Length(1, 50), validation.Match(regexp.MustCompile(`^[A-Za-z0-9 ]+$`)).Error("Should have only latin letters, numbers or spaces")),
		validation.Field(&c.RatingLowerBound, validation.NotNil, validation.Min(500), validation.Max(5000)),
		validation.Field(&c.Red, validation.NotNil),
		validation.Field(&c.Green, validation.NotNil),
		validation.Field(&c.Blue, validation.NotNil),
	)
}

func New(id uint8, displayName string, ratingLowerBound int16, red uint8, green uint8, blue uint8) (*ContestantSkillLevel, error) {
	c := ContestantSkillLevel{
		Id:               &id,
		DisplayName:      &displayName,
		RatingLowerBound: &ratingLowerBound,
		Red:              &red,
		Green:            &green,
		Blue:             &blue,
	}
	if err := c.Validate(); err != nil {
		return nil, err
	}
	return &c, nil
}

func NewFromJson(data []byte) (*ContestantSkillLevel, error) {
	var skillLevel ContestantSkillLevel
	if err := json.Unmarshal([]byte(data), &skillLevel); err != nil {
		return nil, err
	}
	if err := skillLevel.Validate(); err != nil {
		return nil, err
	}
	return &skillLevel, nil
}
