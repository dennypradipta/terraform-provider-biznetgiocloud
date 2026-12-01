package provider

import (
	"context"
	"reflect"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	fwprovider "github.com/hashicorp/terraform-plugin-framework/provider"
	fwresource "github.com/hashicorp/terraform-plugin-framework/resource"
)

// modelTags ambil daftar tag tfsdk dari sebuah struct model.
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
		{"keypair", NewKeypairResource(), keypairModel{}, &fwresource.SchemaResponse{}},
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
			t.Errorf("%s: tidak ada di model=%v, tidak ada di schema=%v", tc.name, missing, extra)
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
		{"os_list", NewOSListDataSource(), osListModel{}, &datasource.SchemaResponse{}},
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
			t.Errorf("%s: tidak ada di model=%v, tidak ada di schema=%v", tc.name, missing, extra)
		}
	}
}

func TestProviderSchemasBuild(t *testing.T) {
	ctx := context.Background()
	p := New("test")()

	metaResp := &fwprovider.MetadataResponse{}
	p.Metadata(ctx, fwprovider.MetadataRequest{}, metaResp)
	if metaResp.TypeName != "biznetgiocloud" {
		t.Errorf("type name = %q, ingin biznetgiocloud", metaResp.TypeName)
	}

	schemaResp := &fwprovider.SchemaResponse{}
	p.Schema(ctx, fwprovider.SchemaRequest{}, schemaResp)
	if schemaResp.Diagnostics.HasError() {
		t.Fatalf("schema error: %v", schemaResp.Diagnostics.Errors())
	}
	for _, want := range []string{"api_key", "base_url", "timeout"} {
		if _, ok := schemaResp.Schema.Attributes[want]; !ok {
			t.Errorf("atribut provider %q hilang", want)
		}
	}

	if len(p.Resources(ctx)) != 2 {
		t.Errorf("jumlah resource = %d, ingin 2", len(p.Resources(ctx)))
	}
	if len(p.DataSources(ctx)) != 2 {
		t.Errorf("jumlah data source = %d, ingin 2", len(p.DataSources(ctx)))
	}
}

func TestIPAddress(t *testing.T) {
	if got := ipAddress("203.0.113.7"); got != "203.0.113.7" {
		t.Errorf("ipAddress = %q", got)
	}
	if got := ipAddress("vm-740.example.com"); got != "" {
		t.Errorf("ipAddress hostname = %q, ingin kosong", got)
	}
	if got := ipAddress(" 10.10.0.5 "); got != "10.10.0.5" {
		t.Errorf("ipAddress dengan spasi = %q", got)
	}
}

func TestFirstKnownFallsBackToRaw(t *testing.T) {
	raw := []byte(`{"success":true,"data":{"private_key":"ABC"}}`)
	if got := firstKnown("", raw, "private_key", "pem"); got != "ABC" {
		t.Errorf("firstKnown = %q, ingin ABC", got)
	}
	if got := firstKnown("sudah-ada", raw, "private_key"); got != "sudah-ada" {
		t.Errorf("firstKnown menimpa nilai known: %q", got)
	}
	if got := firstKnown("", []byte("bukan json"), "private_key"); got != "" {
		t.Errorf("firstKnown untuk body rusak = %q, ingin kosong", got)
	}
}
