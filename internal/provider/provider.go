package provider

import (
	"context"
	"os"
	"time"

	"github.com/dennypradipta/terraform-provider-biznetgiocloud/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var _ provider.Provider = (*biznetgiocloudProvider)(nil)

type biznetgiocloudProvider struct {
	version string
}

type providerModel struct {
	APIKey  types.String `tfsdk:"api_key"`
	BaseURL types.String `tfsdk:"base_url"`
	Timeout types.Int64  `tfsdk:"timeout"`
}

// New mengembalikan factory provider. version diisi dari build flag.
func New(version string) func() provider.Provider {
	return func() provider.Provider {
		return &biznetgiocloudProvider{version: version}
	}
}

func (p *biznetgiocloudProvider) Metadata(_ context.Context, _ provider.MetadataRequest, resp *provider.MetadataResponse) {
	resp.TypeName = "biznetgiocloud"
	resp.Version = p.version
}

func (p *biznetgiocloudProvider) Schema(_ context.Context, _ provider.SchemaRequest, resp *provider.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "Provider untuk Biznet GIO (NEO Lite, dan nanti produk lain) lewat Portal API.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Token portal. Bisa juga dari `BIZNETGIOCLOUD_API_KEY` atau `BIZNETGIO_API_KEY`.",
			},
			"base_url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Default `https://api.portal.biznetgio.com/v1`.",
			},
			"timeout": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "Timeout HTTP per request dalam detik. Default 30.",
			},
		},
	}
}

func (p *biznetgiocloudProvider) Configure(ctx context.Context, req provider.ConfigureRequest, resp *provider.ConfigureResponse) {
	var cfg providerModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &cfg)...)
	if resp.Diagnostics.HasError() {
		return
	}

	token := firstNonEmpty(cfg.APIKey.ValueString(), env("BIZNETGIOCLOUD_API_KEY", "BIZNETGIO_API_KEY"))
	if token == "" {
		resp.Diagnostics.AddError(
			"API key kosong",
			"Set atribut api_key atau env BIZNETGIOCLOUD_API_KEY.",
		)
		return
	}

	baseURL := firstNonEmpty(cfg.BaseURL.ValueString(), env("BIZNETGIOCLOUD_BASE_URL", "BIZNETGIO_BASE_URL"))

	timeout := 30 * time.Second
	if !cfg.Timeout.IsNull() && !cfg.Timeout.IsUnknown() {
		timeout = time.Duration(cfg.Timeout.ValueInt64()) * time.Second
	}

	client := api.New(baseURL, token, timeout)
	resp.DataSourceData = client
	resp.ResourceData = client
}

func (p *biznetgiocloudProvider) Resources(_ context.Context) []func() resource.Resource {
	return []func() resource.Resource{
		NewKeypairResource,
		NewKeypairProResource,
		NewVMResource,
		NewVMProResource,
	}
}

func (p *biznetgiocloudProvider) DataSources(_ context.Context) []func() datasource.DataSource {
	return []func() datasource.DataSource{
		NewProductsDataSource,
		NewProductsProDataSource,
		NewOSListDataSource,
		NewOSListProDataSource,
	}
}

// client ambil *api.Client dari ProviderData dengan pesan error yang jelas.
func client(data any, diags *diag.Diagnostics) *api.Client {
	client, ok := data.(*api.Client)
	if !ok {
		diags.AddError(
			"Provider belum siap",
			"Terraform memanggil resource/data source sebelum provider di.Configure.",
		)
		return nil
	}
	return client
}

// client mengembalikan *api.Client dari ProviderData dengan pesan error yang
// jelas. configureClient dipakai resource.Configure, yang boleh dipanggil
// sebelum provider dikonfigurasi.
func configureClient(data any, diags *diag.Diagnostics) *api.Client {
	if data == nil {
		return nil
	}
	return client(data, diags)
}

// productLine adalah nama komersial lini VM, dipakai di deskripsi dan pesan error.
func productLine(pro bool) string {
	if pro {
		return "NEO Lite Pro"
	}
	return "NEO Lite"
}

// serviceKey adalah nama path API, dipakai untuk id internal data source.
func serviceKey(pro bool) string {
	if pro {
		return "neolite-pros"
	}
	return "neolites"
}

func env(names ...string) string {
	for _, name := range names {
		if v := os.Getenv(name); v != "" {
			return v
		}
	}
	return ""
}

func firstNonEmpty(values ...string) string {
	for _, v := range values {
		if v != "" {
			return v
		}
	}
	return ""
}
