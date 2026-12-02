package provider

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
)

// modelTags collects the tfsdk tags from a model struct.
func modelTags(model any) map[string]bool {
	tags := map[string]bool{}
	t := reflect.TypeOf(model)
	for i := 0; i < t.NumField(); i++ {
		if tag := t.Field(i).Tag.Get("tfsdk"); tag != "" {
			tags[tag] = true
		}
	}
	return tags
}

func diffTags(attrs map[string]bool, tags map[string]bool) (missing, extra []string) {
	for name := range attrs {
		if !tags[name] {
			missing = append(missing, name)
		}
	}
	for name := range tags {
		if !attrs[name] {
			extra = append(extra, name)
		}
	}
	return missing, extra
}

func TestResourceModelsMatchSchema(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name   string
		res    fwresource.Resource
		model  any
		schema *fwresource.SchemaResponse
	}{
		{"vm", NewVMResource(), vmModel{}, &fwresource.SchemaResponse{}},
		{"vm_pro", NewVMProResource(), vmModel{}, &fwresource.SchemaResponse{}},
		{"keypair", NewKeypairResource(), keypairModel{}, &fwresource.SchemaResponse{}},
		{"keypair_pro", NewKeypairProResource(), keypairModel{}, &fwresource.SchemaResponse{}},
	}

	for _, tc := range cases {
		tc.res.Schema(ctx, fwresource.SchemaRequest{}, tc.schema)
		if tc.schema.Diagnostics.HasError() {
			t.Fatalf("%s: schema error: %v", tc.name, tc.schema.Diagnostics.Errors())
		}

		attrs := map[string]bool{}
		for name := range tc.schema.Schema.Attributes {
			attrs[name] = true
		}

		missing, extra := diffTags(attrs, modelTags(tc.model))
		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("%s: missing from model=%v, missing from schema=%v", tc.name, missing, extra)
		}
	}
}

func TestDataSourceModelsMatchSchema(t *testing.T) {
	ctx := context.Background()

	cases := []struct {
		name   string
		ds     datasource.DataSource
		model  any
		schema *datasource.SchemaResponse
	}{
		{"products", NewProductsDataSource(), productsModel{}, &datasource.SchemaResponse{}},
		{"products_pro", NewProductsProDataSource(), productsModel{}, &datasource.SchemaResponse{}},
		{"os_list", NewOSListDataSource(), osListModel{}, &datasource.SchemaResponse{}},
		{"os_list_pro", NewOSListProDataSource(), osListModel{}, &datasource.SchemaResponse{}},
	}

	for _, tc := range cases {
		tc.ds.Schema(ctx, datasource.SchemaRequest{}, tc.schema)
		if tc.schema.Diagnostics.HasError() {
			t.Fatalf("%s: schema error: %v", tc.name, tc.schema.Diagnostics.Errors())
		}

		attrs := map[string]bool{}
		for name := range tc.schema.Schema.Attributes {
			attrs[name] = true
		}

		missing, extra := diffTags(attrs, modelTags(tc.model))
		if len(missing) > 0 || len(extra) > 0 {
			t.Errorf("%s: missing from model=%v, missing from schema=%v", tc.name, missing, extra)
		}
	}
}

func TestProviderSchemasBuild(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	metaResp := &fwprovider.MetadataResponse{}
	p.Metadata(ctx, fwprovider.MetadataRequest{}, metaResp)
	if metaResp.TypeName != "biznetgiocloud" {
		t.Errorf("type name = %q, want biznetgiocloud", metaResp.TypeName)
	}

	schemaResp := &fwprovider.SchemaResponse{}
	p.Schema(ctx, fwprovider.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema error: %v", schemaResp.Diagnostics.Errors())
	}
	for _, want := range []string{"api_key", "base_url", "timeout"} {
		if _, ok := schemaResp.Schema.Attributes[want]; !ok {
			t.Errorf("provider attribute %q is missing", want)
		}
	}

	resources := p.Resources(ctx)
	if len(resources) != 4 {
		t.Errorf("resource count = %d, want 4", len(resources))
	}
	dataSources := p.DataSources(ctx)
	if len(dataSources) != 4 {
		t.Errorf("data source count = %d, want 4", len(dataSources))
	}
}

func TestTypeNames(t *testing.T) {
	ctx := context.Background()

	resources := []struct {
		factory func() fwresource.Resource
		want    string
	}{
		{NewVMResource, "biznetgiocloud_neolite_vm"},
		{NewVMProResource, "biznetgiocloud_neolite_pro_vm"},
		{NewKeypairResource, "biznetgiocloud_neolite_keypair"},
		{NewKeypairProResource, "biznetgiocloud_neolite_pro_keypair"},
	}
	for _, tc := range resources {
		resp := &fwresource.MetadataResponse{}
		tc.factory().Metadata(ctx, fwresource.MetadataRequest{ProviderTypeName: "biznetgiocloud"}, resp)
		if resp.TypeName != tc.want {
			t.Errorf("resource type = %q, want %q", resp.TypeName, tc.want)
		}
	}

	dataSources := []struct {
		factory func() datasource.DataSource
		want    string
	}{
		{NewProductsDataSource, "biznetgiocloud_neolite_products"},
		{NewProductsProDataSource, "biznetgiocloud_neolite_pro_products"},
		{NewOSListDataSource, "biznetgiocloud_neolite_os_list"},
		{NewOSListProDataSource, "biznetgiocloud_neolite_pro_os_list"},
	}
	for _, tc := range dataSources {
		resp := &datasource.MetadataResponse{}
		tc.factory().Metadata(ctx, datasource.MetadataRequest{ProviderTypeName: "biznetgiocloud"}, resp)
		if resp.TypeName != tc.want {
			t.Errorf("data source type = %q, want %q", resp.TypeName, tc.want)
		}
	}
}

func TestIPAddress(t *testing.T) {
	for _, tc := range []struct {
		domain  string
		address string
		want    string
	}{
		{domain: "203.0.113.7", want: "203.0.113.7"},
		{domain: "vm-740.example.com", want: ""},
		{domain: " 10.10.0.5 ", want: "10.10.0.5"},
		{domain: "", address: "139.190.97.252/21", want: "139.190.97.252"},
		{domain: "", address: " 139.190.98.5/21 ", want: "139.190.98.5"},
		{domain: "203.0.113.7", address: "139.190.97.252/21", want: "203.0.113.7"},
	} {
		if got := ipAddress(tc.domain, tc.address); got != tc.want {
			t.Errorf("ipAddress(%q, %q) = %q, want %q", tc.domain, tc.address, got, tc.want)
		}
	}
}

func TestFirstKnownFallsBackToRaw(t *testing.T) {
	raw := []byte(`{"success":true,"data":{"private_key":"ABC"}}`)
	if got := firstKnown("", raw, "private_key", "pem"); got != "ABC" {
		t.Errorf("firstKnown = %q, want ABC", got)
	}
	if got := firstKnown("already-set", raw, "private_key"); got != "already-set" {
		t.Errorf("firstKnown overwrote the known value: %q", got)
	}
	if got := firstKnown("", []byte("not json"), "private_key"); got != "" {
		t.Errorf("firstKnown for a broken body = %q, want empty", got)
	}
}
