package scopegen_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/getsphericon/sphericon/internal/scopegen"
)

func TestSystemEventCatalogueRequiresAUseDecisionForNewChannels(t *testing.T) {
	input := []byte(`{"components":{"schemas":{
	  "SystemEventAction":{"enum":["message.clicked"]},
	  "SystemHistoryEvent":{
	    "oneOf":[{"$ref":"#/components/schemas/Click"}],
	    "discriminator":{"mapping":{"message.clicked":"#/components/schemas/Click"}}
	  },
	  "Click":{
	    "properties":{
	      "action":{"enum":["message.clicked"]},
	      "channel":{"enum":["email","telegram"]},
	      "properties":{"type":"null"}
	    },
	    "x-system-event":{
	      "group":"email","identity":"linked","erasure":"delete","filterKeys":[],"anonymousProperties":[],
	      "channelUses":[{"channel":"email","uses":{"history":true,"count":true,"rule":true,"start":true,"exit":true,"goal":true,"wait":true,"webhook":true}}]
	    }
	  }
	}}}`)

	_, err := scopegen.SystemEventCatalogue.Generate(input)
	require.ErrorContains(t, err, "every applicable Channel needs explicit use decisions")
}
