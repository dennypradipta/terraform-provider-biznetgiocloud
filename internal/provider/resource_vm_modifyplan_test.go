package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/resource"
	resourceschema "github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-go/tftypes"
)

// testVMRaw membuat nilai tfsdk lengkap dengan semua atribut null, kecuali
// override yang diberikan. Dipakai untuk menguji ModifyPlan tanpa state asli.
func testVMRaw(ctx context.Context, schema resourceschema.Schema, overrides map[string]string) tftypes.Value {
	typ := schema.Type().TerraformType(ctx).(tftypes.Object)
	values := make(map[string]tftypes.Value, len(typ.AttributeTypes))
	for name, attrType := range typ.AttributeTypes {
		values[name] = tftypes.NewValue(attrType, nil)
	}
	for name, value := range overrides {
		values[name] = tftypes.NewValue(typ.AttributeTypes[name], value)
	}
	return tftypes.NewValue(typ, values)
}

func TestModifyPlanAllowsImportedDescription(t *testing.T) {
	ctx := context.Background()
	r := NewVMResource()
	modifier := r.(resource.ResourceWithModifyPlan)

	schemaResp := &resource.SchemaResponse{}
	r.Schema(ctx, resource.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema: %v", schemaResp.Diagnostics.Errors())
	}

	req := resource.ModifyPlanRequest{
		State: tfsdk.State{
			Raw:    testVMRaw(ctx, schemaResp.Schema, map[string]string{"description": "2,4,60,1"}),
			Schema: schemaResp.Schema,
		},
		Config: tfsdk.Config{
			Raw:    testVMRaw(ctx, schemaResp.Schema, map[string]string{"description": "Database primer"}),
			Schema: schemaResp.Schema,
		},
	}
	resp := &resource.ModifyPlanResponse{}
	modifier.ModifyPlan(ctx, req, resp)

	if resp.Diagnostics.HasError() {
		t.Fatalf("ModifyPlan menolak description hasil import: %v", resp.Diagnostics.Errors())
	}
}
