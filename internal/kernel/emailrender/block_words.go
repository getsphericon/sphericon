package emailrender

import (
	"github.com/getsphericon/sphericon/internal/kernel/i18n"
	"github.com/getsphericon/sphericon/libs/email-editor/emailblocksrender"
)

// blockMessages are the catalog's words of each Kind of an Email block's Violation.
var blockMessages = map[emailblocksrender.Kind]i18n.ID{
	emailblocksrender.KindDocumentTooLarge:        i18n.BlocksDocumentTooLarge,
	emailblocksrender.KindNotJSON:                 i18n.BlocksNotJson,
	emailblocksrender.KindTooDeep:                 i18n.BlocksTooDeep,
	emailblocksrender.KindTooManyNodes:            i18n.BlocksTooManyNodes,
	emailblocksrender.KindMissing:                 i18n.BlocksMissing,
	emailblocksrender.KindUnknownKey:              i18n.BlocksUnknownKey,
	emailblocksrender.KindType:                    i18n.BlocksType,
	emailblocksrender.KindValue:                   i18n.BlocksValue,
	emailblocksrender.KindOneOf:                   i18n.BlocksOneOf,
	emailblocksrender.KindMinimum:                 i18n.BlocksMinimum,
	emailblocksrender.KindMaximum:                 i18n.BlocksMaximum,
	emailblocksrender.KindMaxLength:               i18n.BlocksMaxLength,
	emailblocksrender.KindColor:                   i18n.BlocksColor,
	emailblocksrender.KindFont:                    i18n.BlocksFont,
	emailblocksrender.KindBlank:                   i18n.BlocksBlank,
	emailblocksrender.KindVariableName:            i18n.BlocksVariableName,
	emailblocksrender.KindVariableFallback:        i18n.BlocksVariableFallback,
	emailblocksrender.KindLiquidInText:            i18n.BlocksLiquidInText,
	emailblocksrender.KindAddressEmpty:            i18n.BlocksAddressEmpty,
	emailblocksrender.KindAddressUnsafe:           i18n.BlocksAddressUnsafe,
	emailblocksrender.KindImageAddressUnsafe:      i18n.BlocksImageAddressUnsafe,
	emailblocksrender.KindAddressNotAbsolute:      i18n.BlocksAddressNotAbsolute,
	emailblocksrender.KindImageAddressNotAbsolute: i18n.BlocksImageAddressNotAbsolute,
}

// jsonTypes are the catalog's names of the JSON types a Violation of KindType names.
// contractcopy-ignore-next-line -- these are JSON Schema's type names, which the validator answers, not the contract's enum.
var jsonTypes = map[string]i18n.ID{
	"integer": i18n.BlocksTypeWholeNumber,
	"boolean": i18n.BlocksTypeBoolean,
	"string":  i18n.BlocksTypeString,
	"number":  i18n.BlocksTypeNumber,
	"object":  i18n.BlocksTypeObject,
	"array":   i18n.BlocksTypeArray,
	"null":    i18n.BlocksTypeNull,
}

// violationWords is why an Email block is refused, in the reader's language. A Violation of no Kind
// is worded by the validator's library, in English alone.
func violationWords(v emailblocksrender.Violation) i18n.Text {
	id, known := blockMessages[v.Kind]
	if !known {
		return i18n.Raw(v.Reason)
	}
	if v.Kind != emailblocksrender.KindType {
		return i18n.Msg(id, v.Args)
	}
	want, _ := v.Args[emailblocksrender.ArgWant].([]string)
	got, _ := v.Args[emailblocksrender.ArgGot].(string)
	var wanted i18n.Text
	for _, t := range want {
		if wanted == nil {
			wanted = typeWords(t)
			continue
		}
		wanted = i18n.Msg(i18n.BlocksTypeOr, map[string]any{"First": wanted, "Second": typeWords(t)})
	}
	return i18n.Msg(id, map[string]any{emailblocksrender.ArgWant: wanted, emailblocksrender.ArgGot: typeWords(got)})
}

func typeWords(t string) i18n.Text {
	if id, known := jsonTypes[t]; known {
		return i18n.Msg(id, nil)
	}
	return i18n.Raw(t)
}
