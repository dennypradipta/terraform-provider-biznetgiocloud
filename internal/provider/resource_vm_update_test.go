package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestCopyCreateOnlyFieldsKeepsPayWithCreditCard(t *testing.T) {
	state := vmModel{PayWithCreditCard: types.BoolNull()}
	plan := vmModel{PayWithCreditCard: types.BoolValue(true)}

	copyCreateOnlyFields(&state, &plan)

	if state.PayWithCreditCard.IsNull() || !state.PayWithCreditCard.ValueBool() {
		t.Errorf("pay_with_credit_card di state = %v, ingin true", state.PayWithCreditCard)
	}
}
