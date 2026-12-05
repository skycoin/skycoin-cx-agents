package agenttrace

import (
	"testing"

	"github.com/skycoin/skycoin-cx-agents/jsoncodec-go/jsoncodecequal"
)

// The generated JSON methods read and write what encoding/json does.
func TestFunctionalJSONCodecMatchesEncodingJSON(t *testing.T) {
	jsoncodecequal.Check(t,
		new(Event),
		new(Image),
	)
}
