package enums_test

import (
	"testing"

	"github.com/Potato-Mart/Backend-Shared-Contract/v53/pkg/contracts/pubsub/customers/bites_enums"
)

func TestBitesEnums(t *testing.T) {
	assertStringEnums(t, []enumCase{
		{
			name:    "bites_enums.BitesPostStatus",
			valid:   []stringEnum{bites_enums.BitesPostStatusPublic, bites_enums.BitesPostStatusHidden, bites_enums.BitesPostStatusDeleted},
			invalid: bites_enums.BitesPostStatus("__invalid__"),
		},
	})
}
