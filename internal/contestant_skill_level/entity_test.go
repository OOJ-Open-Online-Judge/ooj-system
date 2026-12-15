package contestantskilllevel

import (
	"testing"
)

var withIdJson = `{"id":0,"display_name":"grandmaster","rating_lower_bound":2500,"red":255,"blue":0,"green":0}`
var withoutIdJson = `{"display_name":"grandmaster","rating_lower_bound":2500,"red":255,"blue":0,"green":0}`

var withoutGreenProperty = `{"display_name":"grandmaster","rating_lower_bound":2500,"red":255,"blue":0}`
var withoutDisplayNameProperty = `{"id":0,"rating_lower_bound":2500,"red":255,"blue":0,"green":0}`

func TestCreateFromJsonWithId(t *testing.T) {
	_, err := NewFromJson([]byte(withIdJson))
	if err != nil {
		t.Errorf("An expected error happened during entity creation while using a valid body")
		t.Errorf("%v", err)
	}
}

func TestCreateFromJsonWithoutId(t *testing.T) {
	_, err := NewFromJson([]byte(withoutIdJson))
	if err != nil {
		t.Errorf("An expected error happened during entity creation while using a valid body")
		t.Errorf("%v", err)
	}
}

func TestCreateWithGreenPropertyMissing(t *testing.T) {
	_, err := NewFromJson([]byte(withoutGreenProperty))
	if err == nil {
		t.Errorf("The function accepted the green field empty when it should not")
		t.Errorf("%v", err)
	}
}

func TestCreateWithDisplayNamePropertyMissing(t *testing.T) {
	_, err := NewFromJson([]byte(withoutGreenProperty))
	if err == nil {
		t.Errorf("The function accepted the display name field empty when it should not")
		t.Errorf("%v", err)
	}
}
