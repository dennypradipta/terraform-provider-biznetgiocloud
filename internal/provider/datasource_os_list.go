package provider

import (
	"context"
	"fmt"

	"github.com/dennypradipta/terraform-provider-biznetgiocloud/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = (*osListDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*osListDataSource)(nil)
)

type osListDataSource struct {
	client *api.Client
	pro    bool
}

type osListModel struct {
	ID        types.String `tfsdk:"id"`
	ProductID types.Int64  `tfsdk:"product_id"`
	OSS       []osModel    `tfsdk:"oss"`
}

type osModel struct {
	Name   types.String `tfsdk:"name"`
	VMID   types.Int64  `tfsdk:"vmid"`
	Node   types.String `tfsdk:"node"`
	MaxMem types.Int64  `tfsdk:"maxmem"`
	MaxCPU types.Int64  `tfsdk:"maxcpu"`
}

func NewOSListDataSource() datasource.DataSource { return &osListDataSource{} }

// NewOSListProDataSource lists the OS templates for NEO Lite Pro packages.
func NewOSListProDataSource() datasource.DataSource { return &osListDataSource{pro: true} }

func (d *osListDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	if d.pro {
		resp.TypeName = req.ProviderTypeName + "_neolite_pro_os_list"
		return
	}
	resp.TypeName = req.ProviderTypeName + "_neolite_os_list"
}

func (d *osListDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	line := productLine(d.pro)
	resp.Schema = schema.Schema{
		MarkdownDescription: "OS templates available for one " + line + " package. The `name` value is used as `select_os`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Fixed ID for this data source.",
			},
			"product_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "The package to look up, from the " + line + " catalog data source.",
			},
			"oss": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "List of OS templates.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":   schema.StringAttribute{Computed: true, MarkdownDescription: "String sent as `select_os`."},
						"vmid":   schema.Int64Attribute{Computed: true, MarkdownDescription: "Proxmox template ID."},
						"node":   schema.StringAttribute{Computed: true, MarkdownDescription: "Node that stores the template."},
						"maxmem": schema.Int64Attribute{Computed: true, MarkdownDescription: "Template RAM limit (MB)."},
						"maxcpu": schema.Int64Attribute{Computed: true, MarkdownDescription: "Template CPU limit."},
					},
				},
			},
		},
	}
}

func (d *osListDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (d *osListDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Provider is not configured", "The data source was called before api_key was available.")
		return
	}

	var data osListModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	images, err := d.service().OSList(ctx, data.ProductID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Failed to read OS list for "+productLine(d.pro), err.Error())
		return
	}

	productID := data.ProductID.ValueInt64()
	data.ID = types.StringValue(fmt.Sprintf("%s-os-%d", serviceKey(d.pro), productID))
	for _, image := range images {
		data.OSS = append(data.OSS, osModel{
			Name:   types.StringValue(image.Name),
			VMID:   types.Int64Value(image.VMID.Int64()),
			Node:   types.StringValue(image.Node),
			MaxMem: types.Int64Value(image.MaxMem.Int64()),
			MaxCPU: types.Int64Value(image.MaxCPU.Int64()),
		})
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *osListDataSource) service() *api.Service {
	if d.pro {
		return d.client.NeolitePro()
	}
	return d.client.Neolite()
}
