package addon

import (
	"fmt"

	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
)

func orgItemRules() *rules.Set {
	return rules.For(new(org.Item),
		rules.Field("ext",
			rules.Assert("01", fmt.Sprintf("item extensions '%s' and '%s' must all be present or all absent", ExtKeyTaxStatus, ExtKeyTaxClass),
				tax.ExtensionsRequireAllOrNone(
					ExtKeyTaxStatus,
					ExtKeyTaxClass,
				),
			),
			rules.Assert("02", fmt.Sprintf("'%s' extension, when set, must be a valid code", ExtKeyTaxStatus),
				tax.ExtensionHasValidCode(ExtKeyTaxStatus),
			),
			rules.Assert("03", fmt.Sprintf("'%s' extension, when set, must be a valid code", ExtKeyTaxClass),
				tax.ExtensionHasValidCode(ExtKeyTaxClass),
			),
			rules.Assert("04", fmt.Sprintf("'%s' extension, when set, must be a valid code", ExtKeySimplesActivity),
				tax.ExtensionHasValidCode(ExtKeySimplesActivity),
			),
		),
	)
}
