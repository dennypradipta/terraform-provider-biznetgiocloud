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

// New returns the provider factory. version is set by the build flag.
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
		MarkdownDescription: "Unofficial provider for Biznet GIO (NEO Lite, and other products later) through the Portal API. It is not affiliated with PT Biznet Gio Nusantara.",
		Attributes: map[string]schema.Attribute{
			"api_key": schema.StringAttribute{
				Optional:            true,
				Sensitive:           true,
				MarkdownDescription: "Portal token. It can also come from `BIZNETGIOCLOUD_API_KEY` or `BIZNETGIO_API_KEY`.",
			},
			"base_url": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Default is `https://api.portal.biznetgio.com/v1`.",
			},
			"timeout": schema.Int64Attribute{
				Optional:            true,
				MarkdownDescription: "HTTP timeout per request in seconds. Default is 30.",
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
			"API key is empty",
			"Set the api_key attribute or the BIZNETGIOCLOUD_API_KEY environment variable.",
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

// client gets *api.Client from ProviderData with a clear error message.
func client(data any, diags *diag.Diagnostics) *api.Client {
	client, ok := data.(*api.Client)
	if !ok {
		diags.AddError(
			"Provider is not ready",
			"Terraform called a resource or data source before the provider was configured.",
		)
		return nil
	}
	return client
}

// configureClient returns *api.Client from ProviderData with a clear error
// message. Resource Configure methods use it, and they may run before the
// provider is configured.
func configureClient(data any, diags *diag.Diagnostics) *api.Client {
	if data == nil {
		return nil
	}
	return client(data, diags)
}

// productLine is the commercial name of a VM product line. It is used in descriptions and error messages.
func productLine(pro bool) string {
	if pro {
		return "NEO Lite Pro"
	}
	return "NEO Lite"
}

// serviceKey is the API path name. It is used for internal data source IDs.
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
