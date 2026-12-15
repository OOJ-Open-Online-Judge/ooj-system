package contestantskilllevel

import (
	"fmt"
	"testing"

	"github.com/google/go-cmp/cmp"
)

var (
	ID           uint8  = 1
	DISPLAY_NAME string = "grandmaster"
	RATING       int16  = 2500
	RED          uint8  = 255
	GREEN        uint8  = 0
	BLUE         uint8  = 0

	RED_OVERFLOW    int = 10000
	BLUE_UNDERFLOW  int = -10000
	RATING_OVERFLOW int = 1000000
)

func entityJson(id any, displayName any, ratingLowerBound any, red any, green any, blue any) []byte {
	out, cnt := "{", 0
	addField := func(field string) {
		if cnt > 0 {
			out += ","
		}
		out += field
		cnt += 1
	}
	if id != nil {
		addField(fmt.Sprintf(`"id":%v`, id))
	}
	if displayName != nil {
		addField(fmt.Sprintf(`"display_name":"%v"`, displayName))
	}
	if ratingLowerBound != nil {
		addField(fmt.Sprintf(`"rating_lower_bound":%v`, ratingLowerBound))
	}
	if red != nil {
		addField(fmt.Sprintf(`"red":%v`, red))
	}
	if green != nil {
		addField(fmt.Sprintf(`"green":%v`, green))
	}
	if blue != nil {
		addField(fmt.Sprintf(`"blue":%v`, blue))
	}
	out += `}`
	return []byte(out)
}

func TestCreateFromJsonWithId(t *testing.T) {
	got, err := NewFromJson(entityJson(ID, DISPLAY_NAME, RATING, RED, GREEN, BLUE))
	if err != nil {
		t.Errorf("An expected error happened during entity creation while using a valid body")
		t.Errorf("%v", err)
	}
	expected := ContestantSkillLevel{&ID, &DISPLAY_NAME, &RATING, &RED, &GREEN, &BLUE}
	if diff := cmp.Diff(&expected, got); diff != "" {
		t.Errorf("objects differ (-expected +got):\n%s", diff)
	}
}

func TestCreateFromJsonWithoutId(t *testing.T) {
	got, err := NewFromJson(entityJson(nil, DISPLAY_NAME, RATING, RED, GREEN, BLUE))
	if err != nil {
		t.Errorf("An expected error happened during entity creation while using a valid body")
		t.Errorf("%v", err)
	}
	expected := ContestantSkillLevel{nil, &DISPLAY_NAME, &RATING, &RED, &GREEN, &BLUE}
	if diff := cmp.Diff(&expected, got); diff != "" {
		t.Errorf("objects differ (-expected +got):\n%s", diff)
	}
}

func TestCreateWithGreenPropertyMissing(t *testing.T) {
	_, err := NewFromJson(entityJson(nil, DISPLAY_NAME, RATING, RED, nil, BLUE))
	if err == nil {
		t.Errorf("The function accepted the green field empty when it should not")
		t.Errorf("%v", err)
	}
}

func TestCreateWithDisplayNamePropertyMissing(t *testing.T) {
	_, err := NewFromJson(entityJson(ID, nil, RATING, RED, GREEN, BLUE))
	if err == nil {
		t.Errorf("The function accepted the display name field empty when it should not")
		t.Errorf("%v", err)
	}
}

func TestCreateWithRedOverflow(t *testing.T) {
	_, err := NewFromJson(entityJson(ID, DISPLAY_NAME, RATING, RED_OVERFLOW, GREEN, BLUE))
	if err == nil {
		t.Errorf("The function accepted a value outside the unsigned 8 bit number boundaries when it should not")
		t.Errorf("%v", err)
	}
}

func TestCreateWithBlueUnderflow(t *testing.T) {
	_, err := NewFromJson(entityJson(ID, DISPLAY_NAME, RATING, RED, GREEN, BLUE_UNDERFLOW))
	if err == nil {
		t.Errorf("The function accepted a value outside the unsigned 8 bit number boundaries when it should not")
		t.Errorf("%v", err)
	}
}

func TestCreateWithRatingOverflow(t *testing.T) {
	_, err := NewFromJson(entityJson(ID, DISPLAY_NAME, RED_OVERFLOW, RED, GREEN, BLUE))
	if err == nil {
		t.Errorf("The function accepted a value outside the unsigned 8 bit number boundaries when it should not")
		t.Errorf("%v", err)
	}
}
