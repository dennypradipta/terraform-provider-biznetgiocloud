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

// NewOSListProDataSource adalah daftar OS untuk paket NEO Lite Pro.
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
		MarkdownDescription: "Template OS yang tersedia untuk satu paket " + line + ". Nilai `name` dipakai sebagai `select_os`.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Id tetap data source ini.",
			},
			"product_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Paket yang ditanyakan, dari data source katalog " + line + ".",
			},
			"oss": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Daftar template OS.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"name":   schema.StringAttribute{Computed: true, MarkdownDescription: "String yang dikirim sebagai `select_os`."},
						"vmid":   schema.Int64Attribute{Computed: true, MarkdownDescription: "Id template Proxmox."},
						"node":   schema.StringAttribute{Computed: true, MarkdownDescription: "Node penyimpan template."},
						"maxmem": schema.Int64Attribute{Computed: true, MarkdownDescription: "Batas RAM template (MB)."},
						"maxcpu": schema.Int64Attribute{Computed: true, MarkdownDescription: "Batas CPU template."},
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
		resp.Diagnostics.AddError("Provider belum terkonfigurasi", "Data source dipanggil sebelum api_key tersedia.")
		return
	}

	var data osListModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	images, err := d.service().OSList(ctx, data.ProductID.ValueInt64())
	if err != nil {
		resp.Diagnostics.AddError("Gagal membaca daftar OS "+productLine(d.pro), err.Error())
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
