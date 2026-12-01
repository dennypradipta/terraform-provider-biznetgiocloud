package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"github.com/dennypradipta/terraform-provider-biznetgiocloud/internal/api"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*keypairResource)(nil)
	_ resource.ResourceWithConfigure   = (*keypairResource)(nil)
	_ resource.ResourceWithImportState = (*keypairResource)(nil)
)

type keypairResource struct {
	client *api.Client
	pro    bool
}

type keypairModel struct {
	ID         types.String `tfsdk:"id"`
	Name       types.String `tfsdk:"name"`
	KeypairID  types.Int64  `tfsdk:"keypair_id"`
	PublicKey  types.String `tfsdk:"public_key"`
	PrivateKey types.String `tfsdk:"private_key"`
}

// privateKeys adalah kemungkinan nama field private key. Endpoint-nya tidak
// dokumentasi, jadi beberapa alias dicoba semua.
var privateKeys = []string{"private_key", "privatekey", "private", "secret_key", "pem"}

func NewKeypairResource() resource.Resource { return &keypairResource{} }

// NewKeypairProResource adalah keypair untuk pool NEO Lite Pro (terpisah dari
// pool NEO Lite).
func NewKeypairProResource() resource.Resource { return &keypairResource{pro: true} }

func (r *keypairResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	if r.pro {
		resp.TypeName = req.ProviderTypeName + "_neolite_pro_keypair"
		return
	}
	resp.TypeName = req.ProviderTypeName + "_neolite_keypair"
}

func (r *keypairResource) service() *api.Service {
	if r.pro {
		return r.client.NeolitePro()
	}
	return r.client.Neolite()
}

func (r *keypairResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	line := productLine(r.pro)
	resp.Schema = schema.Schema{
		MarkdownDescription: "SSH keypair di pool " + line + ". Private key hanya muncul sekali, di response create.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Sama seperti `keypair_id`.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"name": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Nama keypair. Mengganti nama membuat ulang keypair.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"keypair_id": schema.Int64Attribute{
				Computed:            true,
				MarkdownDescription: "Id keypair, dipakai resource VM " + line + ".",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},
			"public_key": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Public key yang digenerate portal.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"private_key": schema.StringAttribute{
				Computed:            true,
				Sensitive:           true,
				MarkdownDescription: "Private key, hanya ada di response create dan dipertahankan di state.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
		},
	}
}

func (r *keypairResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (r *keypairResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data keypairModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	keypair, raw, err := r.service().KeypairCreate(ctx, data.Name.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Gagal membuat keypair", err.Error())
		return
	}

	data.ID = types.StringValue(keypair.KeypairID.String())
	data.KeypairID = types.Int64Value(keypair.KeypairID.Int64())
	data.PublicKey = types.StringValue(firstKnown(keypair.PublicKey, raw, "public_key", "pubkey"))
	private := firstKnown("", raw, privateKeys...)
	if private == "" {
		resp.Diagnostics.AddAttributeWarning(
			path.Root("private_key"),
			"Private key tidak ada di response",
			fmt.Sprintf("Portal tidak mengembalikan field private key; cek response: %s", string(raw)),
		)
	}
	data.PrivateKey = types.StringValue(private)

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *keypairResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data keypairModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	keypairs, err := r.service().Keypairs(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Gagal membaca keypair", err.Error())
		return
	}

	for _, k := range keypairs {
		if k.KeypairID.Int64() != data.KeypairID.ValueInt64() {
			continue
		}
		data.Name = types.StringValue(k.Name)
		data.PublicKey = types.StringValue(k.PublicKey)
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
		return
	}

	resp.State.RemoveResource(ctx)
}

func (r *keypairResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data keypairModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *keypairResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data keypairModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}

	if err := r.service().KeypairDelete(ctx, data.KeypairID.ValueInt64()); err != nil && !api.IsNotFound(err) {
		resp.Diagnostics.AddError("Gagal menghapus keypair", err.Error())
	}
}

func (r *keypairResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	id, err := strconv.ParseInt(req.ID, 10, 64)
	if err != nil {
		resp.Diagnostics.AddError(
			"Format id salah",
			fmt.Sprintf("Import biznetgiocloud_neolite_keypair pakai keypair_id numerik, bukan %q.", req.ID),
		)
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("keypair_id"), id)...)
}

// firstKnown mengambil nilai dari struct yang sudah di-decode, fallback ke
// raw map kalau field-nya bernama lain.
func firstKnown(known string, raw []byte, keys ...string) string {
	if known != "" {
		return known
	}
	var v map[string]any
	if json.Unmarshal(raw, &v) != nil {
		return ""
	}
	if inner, ok := v["data"].(map[string]any); ok {
		v = inner
	}
	for _, key := range keys {
		if s, ok := v[key].(string); ok && s != "" {
			return s
		}
	}
	return ""
}
