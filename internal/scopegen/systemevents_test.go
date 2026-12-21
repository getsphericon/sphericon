package scopegen_test

import (
	"strings"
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

// A surface can omit a Channel or a use, and add a field unrelated to matching.
func TestSystemEventProjectionCanNarrowDeliveryButCannotStartOnEmail(t *testing.T) {
	const email = `{"channel":"email","uses":{"history":true,"count":true,"rule":false,"start":false,"exit":false,"goal":false,"wait":false,"webhook":true}}`
	const sms = `{"channel":"sms","uses":{"history":true,"count":true,"rule":true,"start":true,"exit":true,"goal":true,"wait":true,"webhook":true}}`
	catalogue := func(channels, decisions, fields, selections string) []byte {
		return []byte(`{"components":{"schemas":{
        "ReservedActionPrefix":{"enum":["message."]},
        ` + selections + `
        "SystemEventAction":{"enum":["message.delivered"]},
        "SystemHistoryEvent":{"oneOf":[{"$ref":"#/components/schemas/Delivery"}],
          "discriminator":{"mapping":{"message.delivered":"#/components/schemas/Delivery"}}},
        "Delivery":{"properties":{
          "action":{"enum":["message.delivered"]},
          "channel":{"enum":[` + channels + `]},
          "properties":{"$ref":"#/components/schemas/Fields"}
        },"x-system-event":{
          "group":"message","identity":"linked","erasure":"delete","filterKeys":[],"anonymousProperties":[],
          "channelUses":[` + decisions + `]
        }},
        "Fields":{"properties":{` + fields + `}}
    }}}`)
	}
	const start = `"AutomationStartAction":{"enum":["message.delivered"]},`
	const otherUses = `"CountSystemEventAction":{"enum":["message.delivered"]},
        "RuleTriggerAction":{"enum":["message.delivered"]},
        "AutomationExitAction":{"enum":["message.delivered"]},
        "AutomationGoalAction":{"enum":["message.delivered"]},
        "AutomationWaitAction":{"enum":["message.delivered"]},`
	core := catalogue(`"email","sms"`, email+","+sms, "", start+otherUses)
	history := strings.Replace(email, `"count":true`, `"count":false`, 1)
	const label = `"label":{"type":"string"}`
	site := catalogue(`"email"`, history, label, "")
	require.NoError(t, scopegen.CheckSystemEventProjection(core, site))

	trigger := strings.Replace(history, `"start":false`, `"start":true`, 1)
	widened := catalogue(`"email"`, trigger, label, start)
	err := scopegen.CheckSystemEventProjection(core, widened)
	require.ErrorContains(t, err, "message.delivered")
	require.ErrorContains(t, err, "start")

	differentNamespace := strings.Replace(string(site), `"message."`, `"email."`, 1)
	err = scopegen.CheckSystemEventProjection(core, []byte(differentNamespace))
	require.ErrorContains(t, err, "ReservedActionPrefix")
}
