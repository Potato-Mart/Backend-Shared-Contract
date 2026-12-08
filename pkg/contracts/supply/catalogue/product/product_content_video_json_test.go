package product

import (
	"encoding/json"
	"reflect"
	"strings"
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/common/localization"
	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/supply/catalogue/classification"
)

func TestProductContentVideoIsAnOptionalMediaRef(t *testing.T) {
	field, exists := reflect.TypeOf(ProductContent{}).FieldByName("Video")
	if !exists || field.Type != reflect.TypeOf((*classification.ObjectMediaRef)(nil)) || field.Tag.Get("json") != "video,omitempty" {
		t.Fatalf("ProductContent.Video = %#v, want *classification.ObjectMediaRef json:video,omitempty", field)
	}

	bare, err := json.Marshal(ProductContent{Name: localization.LocalizedName{}})
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(bare), `"video"`) {
		t.Fatalf("absent video must be omitted: %s", bare)
	}

	content := ProductContent{Video: &classification.ObjectMediaRef{Code: "MEDIA-VIDEO-1", Caption: "How to cook"}}
	payload, err := json.Marshal(content)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(payload), `"video":{"code":"MEDIA-VIDEO-1","caption":"How to cook"}`) {
		t.Fatalf("video JSON = %s", payload)
	}
	var decoded ProductContent
	if err := json.Unmarshal(payload, &decoded); err != nil || !reflect.DeepEqual(decoded, content) {
		t.Fatalf("round trip = %+v, %v", decoded, err)
	}
}
