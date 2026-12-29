package addon_test

import (
	"testing"

	"github.com/invopop/gobl.br.nfe/addon"
	"github.com/invopop/gobl/cbc"
	"github.com/invopop/gobl/org"
	"github.com/invopop/gobl/rules"
	"github.com/invopop/gobl/tax"
	"github.com/stretchr/testify/assert"
)

func TestItemValidation(t *testing.T) {
	tests := []struct {
		name string
		item *org.Item
		err  string
	}{
		{
			name: "nil item",
			item: nil,
		},
		{
			name: "without IBS/CBS extensions",
			item: &org.Item{
				Name: "Test",
			},
		},
		{
			name: "with both IBS/CBS extensions",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyTaxStatus: "000",
					addon.ExtKeyTaxClass:  "000001",
				}),
			},
		},
		{
			name: "only tax status extension",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyTaxStatus: "000",
				}),
			},
			err: "item extensions 'br-nfe-tax-status' and 'br-nfe-tax-class' must all be present or all absent",
		},
		{
			name: "only tax class extension",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyTaxClass: "000001",
				}),
			},
			err: "item extensions 'br-nfe-tax-status' and 'br-nfe-tax-class' must all be present or all absent",
		},
		{
			name: "invalid tax status code",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyTaxStatus: "abc",
					addon.ExtKeyTaxClass:  "000001",
				}),
			},
			err: "'br-nfe-tax-status' extension, when set, must be a valid code",
		},
		{
			name: "invalid tax class code",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeyTaxStatus: "000",
					addon.ExtKeyTaxClass:  "1",
				}),
			},
			err: "'br-nfe-tax-class' extension, when set, must be a valid code",
		},
		{
			name: "with Simples activity",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeySimplesActivity: "01",
				}),
			},
		},
		{
			name: "invalid Simples activity code",
			item: &org.Item{
				Name: "Test",
				Ext: tax.ExtensionsOf(cbc.CodeMap{
					addon.ExtKeySimplesActivity: "07",
				}),
			},
			err: "'br-nfe-simples-activity' extension, when set, must be a valid code",
		},
	}

	for _, ts := range tests {
		t.Run(ts.name, func(t *testing.T) {
			err := rules.Validate(ts.item, withAddonContext())
			if ts.err == "" {
				assert.NoError(t, err)
			} else {
				if assert.Error(t, err) {
					assert.Contains(t, err.Error(), ts.err)
				}
			}
		})
	}
}
