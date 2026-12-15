package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// A VM set to start at boot outside Terraform must not be switched off by an apply that does not mention autostart.
// This happens when a module leaves autostart out (null) for a VM placed on a node.
func TestLeavingAutostartOutKeepsTheSettingOnTheServer(t *testing.T) {
	a, ok := vmSchema(t).Schema.Attributes["autostart"].(schema.BoolAttribute)
	if !ok {
		t.Fatal("autostart is not a bool attribute")
	}
	if !a.Optional || !a.Computed || a.Default != nil {
		t.Fatalf("autostart must be optional and computed with no default: %+v", a)
	}
	plan := func(config, state types.Bool) types.Bool {
		req := planmodifier.BoolRequest{ConfigValue: config, StateValue: state, PlanValue: types.BoolUnknown()}
		if config.IsNull() {
			req.PlanValue = types.BoolUnknown()
		} else {
			req.PlanValue = config
		}
		resp := &planmodifier.BoolResponse{PlanValue: req.PlanValue}
		for _, m := range a.PlanModifiers {
			m.PlanModifyBool(context.Background(), req, resp)
		}
		return resp.PlanValue
	}
	if got := plan(types.BoolNull(), types.BoolValue(true)); !got.Equal(types.BoolValue(true)) {
		t.Errorf("left out, on at the server: plan is %v, want true", got)
	}
	if got := plan(types.BoolNull(), types.BoolValue(false)); !got.Equal(types.BoolValue(false)) {
		t.Errorf("left out, off at the server: plan is %v, want false", got)
	}
	if got := plan(types.BoolValue(false), types.BoolValue(true)); !got.Equal(types.BoolValue(false)) {
		t.Errorf("set to false: plan is %v, want false (a setting in the configuration is still applied)", got)
	}
	if got := plan(types.BoolValue(true), types.BoolValue(false)); !got.Equal(types.BoolValue(true)) {
		t.Errorf("set to true: plan is %v, want true", got)
	}
}
