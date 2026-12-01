package provider

import (
	"context"

	"github.com/dennypradipta/terraform-provider-biznetgiocloud/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ datasource.DataSource              = (*productsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*productsDataSource)(nil)
)

type productsDataSource struct {
	client *api.Client
	pro    bool
}

type productsModel struct {
	ID       types.String   `tfsdk:"id"`
	Products []productModel `tfsdk:"products"`
}

type productModel struct {
	ProductID      types.Int64      `tfsdk:"product_id"`
	Name           types.String     `tfsdk:"name"`
	Description    types.String     `tfsdk:"description"`
	CategoryID     types.Int64      `tfsdk:"category_id"`
	CategoryName   types.String     `tfsdk:"category_name"`
	Cores          types.Int64      `tfsdk:"cores"`
	Memory         types.Int64      `tfsdk:"memory"`
	AllowDowngrade types.Bool       `tfsdk:"allow_downgrade"`
	Billing        []productBilling `tfsdk:"billing"`
}

type productBilling struct {
	Label types.String `tfsdk:"label"`
	Cycle types.String `tfsdk:"cycle"`
	Price types.Int64  `tfsdk:"price"`
}

func NewProductsDataSource() datasource.DataSource { return &productsDataSource{} }

// NewProductsProDataSource adalah katalog NEO Lite Pro.
func NewProductsProDataSource() datasource.DataSource { return &productsDataSource{pro: true} }

func (d *productsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	if d.pro {
		resp.TypeName = req.ProviderTypeName + "_neolite_pro_products"
		return
	}
	resp.TypeName = req.ProviderTypeName + "_neolite_products"
}

func (d *productsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	line := productLine(d.pro)
	resp.Schema = schema.Schema{
		MarkdownDescription: "Daftar paket " + line + " di akun ini, lengkap dengan spek dan harga per siklus.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Id tetap data source ini.",
			},
			"products": schema.ListNestedAttribute{
				Computed:            true,
				MarkdownDescription: "Paket yang tersedia, terurut `product_id`.",
				NestedObject: schema.NestedAttributeObject{
					Attributes: map[string]schema.Attribute{
						"product_id":      schema.Int64Attribute{Computed: true, MarkdownDescription: "Id paket, dipakai resource VM " + line + "."},
						"name":            schema.StringAttribute{Computed: true, MarkdownDescription: "Label paket, mis. `MS 4.2`."},
						"description":     schema.StringAttribute{Computed: true, MarkdownDescription: "Deskripsi paket."},
						"category_id":     schema.Int64Attribute{Computed: true, MarkdownDescription: "Id kategori."},
						"category_name":   schema.StringAttribute{Computed: true, MarkdownDescription: "Nama kategori."},
						"cores":           schema.Int64Attribute{Computed: true, MarkdownDescription: "Jumlah vCPU."},
						"memory":          schema.Int64Attribute{Computed: true, MarkdownDescription: "RAM dalam MB."},
						"allow_downgrade": schema.BoolAttribute{Computed: true, MarkdownDescription: "Apakah downgrade paket dibolehkan."},
						"billing": schema.ListNestedAttribute{
							Computed:            true,
							MarkdownDescription: "Harga per siklus billing.",
							NestedObject: schema.NestedAttributeObject{
								Attributes: map[string]schema.Attribute{
									"label": schema.StringAttribute{Computed: true, MarkdownDescription: "Label siklus, mis. Bulanan."},
									"cycle": schema.StringAttribute{Computed: true, MarkdownDescription: "Kode siklus: m, a, q, s, b, t, p4, p5."},
									"price": schema.Int64Attribute{Computed: true, MarkdownDescription: "Harga dalam rupiah."},
								},
							},
						},
					},
				},
			},
		},
	}
}

func (d *productsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (d *productsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	if d.client == nil {
		resp.Diagnostics.AddError("Provider belum terkonfigurasi", "Data source dipanggil sebelum api_key tersedia.")
		return
	}

	products, err := d.service().Products(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Gagal membaca paket "+productLine(d.pro), err.Error())
		return
	}

	data := productsModel{ID: types.StringValue(serviceKey(d.pro) + "-products")}
	for _, p := range products {
		item := productModel{
			ProductID:      types.Int64Value(p.ProductID.Int64()),
			Name:           types.StringValue(p.Name),
			Description:    types.StringValue(p.Description),
			CategoryID:     types.Int64Value(p.CategoryID.Int64()),
			CategoryName:   types.StringValue(p.CategoryName),
			Cores:          types.Int64Value(p.Options.Cores.Int64()),
			Memory:         types.Int64Value(p.Options.Memory.Int64()),
			AllowDowngrade: types.BoolValue(p.Options.AllowDowngrade.Bool()),
		}
		for _, b := range p.Billing {
			item.Billing = append(item.Billing, productBilling{
				Label: types.StringValue(b.Label),
				Cycle: types.StringValue(b.Cycle),
				Price: types.Int64Value(b.Price.Int64()),
			})
		}
		data.Products = append(data.Products, item)
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (d *productsDataSource) service() *api.Service {
	if d.pro {
		return d.client.NeolitePro()
	}
	return d.client.Neolite()
}
