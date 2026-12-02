package provider

import (
	"context"
	"fmt"
	"net"
	"regexp"
	"strings"
	"time"

	"github.com/dennypradipta/terraform-provider-biznetgiocloud/internal/api"
	"github.com/hashicorp/terraform-plugin-framework-timeouts/resource/timeouts"
	"github.com/hashicorp/terraform-plugin-framework-validators/stringvalidator"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/schema/validator"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

var (
	_ resource.Resource                = (*vmResource)(nil)
	_ resource.ResourceWithConfigure   = (*vmResource)(nil)
	_ resource.ResourceWithImportState = (*vmResource)(nil)
	_ resource.ResourceWithModifyPlan  = (*vmResource)(nil)
)

type vmResource struct {
	client *api.Client
	pro    bool
}

type vmModel struct {
	ID                types.String `tfsdk:"id"`
	VMName            types.String `tfsdk:"vm_name"`
	Description       types.String `tfsdk:"description"`
	SSHUser           types.String `tfsdk:"ssh_and_console_user"`
	ConsolePassword   types.String `tfsdk:"console_password"`
	ProductID         types.Int64  `tfsdk:"product_id"`
	SelectOS          types.String `tfsdk:"select_os"`
	KeypairID         types.Int64  `tfsdk:"keypair_id"`
	Cycle             types.String `tfsdk:"cycle"`
	PayWithCreditCard types.Bool   `tfsdk:"pay_with_credit_card"`
	PromoCode         types.String `tfsdk:"promocode"`
	PowerState        types.String `tfsdk:"power_state"`
	RebuildOS         types.String `tfsdk:"rebuild_os"`
	DiskSize          types.Int64  `tfsdk:"disk_size"`

	Status            types.String `tfsdk:"status"`
	OrderID           types.String `tfsdk:"order_id"`
	Domain            types.String `tfsdk:"domain"`
	IPAddress         types.String `tfsdk:"ip_address"`
	OSName            types.String `tfsdk:"osname"`
	Region            types.String `tfsdk:"region"`
	RegionLabel       types.String `tfsdk:"region_label"`
	CIUser            types.String `tfsdk:"ciuser"`
	CIPassword        types.String `tfsdk:"cipassword"`
	Uptime            types.Int64  `tfsdk:"uptime"`
	MaxDisk           types.Int64  `tfsdk:"maxdisk"`
	MaxMem            types.Int64  `tfsdk:"maxmem"`
	Mem               types.Int64  `tfsdk:"mem"`
	CPUs              types.Int64  `tfsdk:"cpus"`
	NextDue           types.String `tfsdk:"next_due"`
	RecurringAmount   types.Int64  `tfsdk:"recurring_amount"`
	BillingCycle      types.String `tfsdk:"billingcycle"`
	ProductName       types.String `tfsdk:"product_name"`
	LastInvoiceID     types.Int64  `tfsdk:"last_invoice_id"`
	LastInvoiceStatus types.String `tfsdk:"last_invoice_status"`
	Raw               types.String `tfsdk:"raw"`

	Timeouts timeouts.Value `tfsdk:"timeouts"`
}

var (
	namePattern    = regexp.MustCompile(`^[a-zA-Z0-9.\-]+$`)
	accountIDRegex = regexp.MustCompile(`^[0-9]+$`)
	hasUpper       = regexp.MustCompile(`[A-Z]`)
	hasLower       = regexp.MustCompile(`[a-z]`)
	hasDigit       = regexp.MustCompile(`\d`)
	alnumOnly      = regexp.MustCompile(`^[a-zA-Z\d]+$`)
	powerStates    = []string{"start", "stop", "suspend", "resume", "shutdown", "reset"}
	billingCycles  = map[string]string{
		"monthly":       "m",
		"quarterly":     "q",
		"semi-annually": "s",
		"semiannually":  "s",
		"annually":      "a",
		"yearly":        "a",
		"biennially":    "b",
		"triennially":   "t",
	}
)

func NewVMResource() resource.Resource { return &vmResource{} }

// NewVMProResource is the NEO Lite Pro VM (dedicated vCPU).
func NewVMProResource() resource.Resource { return &vmResource{pro: true} }

func (r *vmResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	if r.pro {
		resp.TypeName = req.ProviderTypeName + "_neolite_pro_vm"
		return
	}
	resp.TypeName = req.ProviderTypeName + "_neolite_vm"
}

func (r *vmResource) service() *api.Service {
	if r.pro {
		return r.client.NeolitePro()
	}
	return r.client.Neolite()
}

func (r *vmResource) Schema(ctx context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		MarkdownDescription: "VM " + productLine(r.pro) + ". Create and upgrade orders create real bills in the portal account.",
		Attributes: map[string]schema.Attribute{
			"id": schema.StringAttribute{
				Computed:            true,
				MarkdownDescription: "Portal account ID.",
				PlanModifiers:       []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"vm_name": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Service name, 6-16 characters. It can be changed after creation.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(6, 16),
					stringvalidator.RegexMatches(namePattern, "only letters, numbers, dots, and dashes"),
				},
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"description": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				MarkdownDescription: "Free-form note. It is only used when ordering.",
			},
			"ssh_and_console_user": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "cloud-init user for SSH and the console. Create-only, 6-32 characters.",
				Validators: []validator.String{
					stringvalidator.LengthBetween(6, 32),
					stringvalidator.RegexMatches(namePattern, "only letters, numbers, dots, and dashes"),
				},
			},
			"console_password": schema.StringAttribute{
				Required:            true,
				Sensitive:           true,
				MarkdownDescription: "Console password. Create-only, at least 8 alphanumeric characters with an uppercase letter, a lowercase letter, and a digit.",
				Validators: []validator.String{
					stringvalidator.LengthAtLeast(8),
					stringvalidator.RegexMatches(alnumOnly, "only letters and numbers"),
					stringvalidator.RegexMatches(hasUpper, "needs at least one uppercase letter"),
					stringvalidator.RegexMatches(hasLower, "needs at least one lowercase letter"),
					stringvalidator.RegexMatches(hasDigit, "needs at least one digit"),
				},
			},
			"product_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "Package for " + productLine(r.pro) + ". Changing the value calls change-package (a new order).",
			},
			"select_os": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "OS template from the OS list data source for " + productLine(r.pro) + ". Create-only; use `rebuild_os` to change the OS.",
			},
			"keypair_id": schema.Int64Attribute{
				Required:            true,
				MarkdownDescription: "NEO Lite keypair. Changing the value calls change-keypair.",
			},
			"cycle": schema.StringAttribute{
				Required:            true,
				MarkdownDescription: "Billing cycle: m, a, q, s, b, t, p4, p5. Create-only.",
				Validators: []validator.String{
					stringvalidator.OneOf("m", "a", "q", "s", "b", "t", "p4", "p5"),
				},
			},
			"pay_with_credit_card": schema.BoolAttribute{
				Optional:            true,
				Computed:            true,
				Default:             booldefault.StaticBool(true),
				MarkdownDescription: "true = the invoice is charged to the card right away. Also used for change-package and disk resize.",
			},
			"promocode": schema.StringAttribute{
				Optional:            true,
				Computed:            true,
				Default:             stringdefault.StaticString(""),
				MarkdownDescription: "Portal promo code. Create-only.",
			},
			"power_state": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "Managed: start, stop, suspend, resume, shutdown, reset. The action runs only when the value changes.",
				Validators: []validator.String{
					stringvalidator.OneOf(powerStates...),
				},
			},
			"rebuild_os": schema.StringAttribute{
				Optional:            true,
				MarkdownDescription: "One-shot OS reinstall. It runs only when the value changes; repeat the same value with a `#timestamp` suffix to trigger it again. It erases the disk.",
			},
			"disk_size": schema.Int64Attribute{
				Optional:            true,
				Computed:            true,
				MarkdownDescription: "Target disk capacity in GB. It can only increase.",
				PlanModifiers:       []planmodifier.Int64{int64planmodifier.UseStateForUnknown()},
			},

			"status":              schema.StringAttribute{Computed: true, MarkdownDescription: "Portal status: Active, Pending, Suspended, Terminated."},
			"order_id":            schema.StringAttribute{Computed: true, MarkdownDescription: "Invoice order ID at create time."},
			"domain":              schema.StringAttribute{Computed: true, MarkdownDescription: "WHMCS domain field; for NEO Lite this is usually the public IP."},
			"ip_address":          schema.StringAttribute{Computed: true, MarkdownDescription: "`domain` is parsed as an IP; empty if it is not an IP."},
			"osname":              schema.StringAttribute{Computed: true, MarkdownDescription: "Installed OS."},
			"region":              schema.StringAttribute{Computed: true, MarkdownDescription: "Region code."},
			"region_label":        schema.StringAttribute{Computed: true, MarkdownDescription: "Region label."},
			"ciuser":              schema.StringAttribute{Computed: true, MarkdownDescription: "cloud-init user."},
			"cipassword":          schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "cloud-init password."},
			"uptime":              schema.Int64Attribute{Computed: true, MarkdownDescription: "Uptime in seconds."},
			"maxdisk":             schema.Int64Attribute{Computed: true, MarkdownDescription: "Disk capacity (Proxmox)."},
			"maxmem":              schema.Int64Attribute{Computed: true, MarkdownDescription: "RAM limit (MB)."},
			"mem":                 schema.Int64Attribute{Computed: true, MarkdownDescription: "RAM in use."},
			"cpus":                schema.Int64Attribute{Computed: true, MarkdownDescription: "CPU limit."},
			"next_due":            schema.StringAttribute{Computed: true, MarkdownDescription: "Next due date."},
			"recurring_amount":    schema.Int64Attribute{Computed: true, MarkdownDescription: "Bill amount per cycle."},
			"billingcycle":        schema.StringAttribute{Computed: true, MarkdownDescription: "Active cycle in the portal format, e.g. monthly."},
			"product_name":        schema.StringAttribute{Computed: true, MarkdownDescription: "Active package label."},
			"last_invoice_id":     schema.Int64Attribute{Computed: true, MarkdownDescription: "Last invoice ID."},
			"last_invoice_status": schema.StringAttribute{Computed: true, MarkdownDescription: "Last invoice status."},
			"raw":                 schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Latest account response; secret fields are masked."},

			"timeouts": timeouts.Attributes(ctx, timeouts.Opts{
				Create: true,
				Update: true,
				Delete: true,
			}),
		},
	}
}

func (r *vmResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configureClient(req.ProviderData, &resp.Diagnostics)
}

func (r *vmResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data vmModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.ready(&resp.Diagnostics) {
		return
	}

	timeout, diags := data.Timeouts.Create(ctx, 20*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	order, err := r.service().CreateVM(ctx, api.CreateVMRequest{
		ProductID:       data.ProductID.ValueInt64(),
		Cycle:           data.Cycle.ValueString(),
		SelectOS:        data.SelectOS.ValueString(),
		KeypairID:       data.KeypairID.ValueInt64(),
		VMName:          data.VMName.ValueString(),
		Description:     data.Description.ValueString(),
		SSHUser:         data.SSHUser.ValueString(),
		ConsolePassword: data.ConsolePassword.ValueString(),
		PromoCode:       data.PromoCode.ValueString(),
		PayWithCC:       api.YesNo(data.PayWithCreditCard.ValueBool()),
	})
	if err != nil {
		resp.Diagnostics.AddError("Failed to order VM", err.Error())
		return
	}

	data.ID = types.StringValue(order.AccountID)
	data.OrderID = types.StringValue(order.OrderID)
	if err := r.waitActive(ctx, order.AccountID); err != nil {
		resp.Diagnostics.AddError(
			"VM did not become active in time",
			fmt.Sprintf("account_id %s: %s", order.AccountID, err),
		)
		return
	}

	// disk_size is stored as the target. If it is larger than the package default,
	// we resize after the VM is active.
	targetDisk := data.DiskSize
	if !targetDisk.IsNull() && !targetDisk.IsUnknown() {
		data.DiskSize = types.Int64Null()
	}

	if err := r.refresh(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read VM after create", err.Error())
		return
	}

	if !targetDisk.IsNull() && !targetDisk.IsUnknown() {
		actual := data.DiskSize.ValueInt64()
		switch want := targetDisk.ValueInt64(); {
		case want > actual:
			if _, err := r.service().ResizeDisk(ctx, data.ID.ValueString(), api.ResizeDiskRequest{
				DiskSize:  want,
				PayWithCC: api.YesNo(data.PayWithCreditCard.ValueBool()),
			}); err != nil {
				resp.Diagnostics.AddError("Failed to resize disk after create", err.Error())
				return
			}
			if err := r.waitActive(ctx, data.ID.ValueString()); err != nil {
				resp.Diagnostics.AddError("VM did not become active again after resize", err.Error())
				return
			}
			data.DiskSize = targetDisk
		case want < actual:
			resp.Diagnostics.AddAttributeError(
				path.Root("disk_size"),
				"Disk can only be enlarged",
				fmt.Sprintf("The package already provides %d GB, but the config asks for %d GB.", actual, want),
			)
			return
		}
	}

	// A power_state other than start means the VM was asked to stop or suspend.
	if state := data.PowerState.ValueString(); state != "" && state != "start" {
		if err := r.service().SetState(ctx, data.ID.ValueString(), state); err != nil {
			resp.Diagnostics.AddError("Failed to change VM power", err.Error())
			return
		}
		if err := r.refresh(ctx, &data); err != nil {
			resp.Diagnostics.AddError("Failed to read VM after power change", err.Error())
			return
		}
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *vmResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data vmModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.ready(&resp.Diagnostics) {
		return
	}

	if err := r.refresh(ctx, &data); err != nil {
		if api.IsNotFound(err) {
			resp.State.RemoveResource(ctx)
			return
		}
		resp.Diagnostics.AddError("Failed to read VM", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

func (r *vmResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan, state vmModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.ready(&resp.Diagnostics) {
		return
	}

	timeout, diags := plan.Timeouts.Update(ctx, 20*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	id := state.ID.ValueString()
	data := state

	copyCreateOnlyFields(&data, &plan)

	if changed(plan.VMName, state.VMName) {
		if err := r.service().Rename(ctx, id, plan.VMName.ValueString()); err != nil {
			resp.Diagnostics.AddError("Failed to rename VM", err.Error())
			return
		}
	}

	if changedInt(plan.KeypairID, state.KeypairID) {
		if err := r.service().AssignKeypair(ctx, id, plan.KeypairID.ValueInt64()); err != nil {
			resp.Diagnostics.AddError("Failed to change keypair", err.Error())
			return
		}
		data.KeypairID = plan.KeypairID
	}

	if changedInt(plan.ProductID, state.ProductID) {
		_, err := r.service().ChangePackage(ctx, id, api.ChangePackageRequest{
			NewProductID: plan.ProductID.ValueInt64(),
			PayWithCC:    api.YesNo(plan.PayWithCreditCard.ValueBool()),
		})
		if err != nil {
			resp.Diagnostics.AddError("Failed to change package", err.Error())
			return
		}
		data.ProductID = plan.ProductID
		if err := r.waitActive(ctx, id); err != nil {
			resp.Diagnostics.AddError("VM did not become active again after package change", err.Error())
			return
		}
	}

	if changedInt(plan.DiskSize, state.DiskSize) && !plan.DiskSize.IsNull() {
		_, err := r.service().ResizeDisk(ctx, id, api.ResizeDiskRequest{
			DiskSize:  plan.DiskSize.ValueInt64(),
			PayWithCC: api.YesNo(plan.PayWithCreditCard.ValueBool()),
		})
		if err != nil {
			resp.Diagnostics.AddError("Failed to resize disk", err.Error())
			return
		}
		data.DiskSize = plan.DiskSize
		if err := r.waitActive(ctx, id); err != nil {
			resp.Diagnostics.AddError("VM did not become active again after resize", err.Error())
			return
		}
	}

	if changed(plan.RebuildOS, state.RebuildOS) && !plan.RebuildOS.IsNull() && !plan.RebuildOS.IsUnknown() {
		image := strings.SplitN(plan.RebuildOS.ValueString(), "#", 2)[0]
		if err := r.service().Rebuild(ctx, id, image); err != nil {
			resp.Diagnostics.AddError("Failed to rebuild OS", err.Error())
			return
		}
		data.RebuildOS = plan.RebuildOS
		if err := r.waitActive(ctx, id); err != nil {
			resp.Diagnostics.AddError("VM did not become active again after rebuild", err.Error())
			return
		}
	}

	if changed(plan.PowerState, state.PowerState) && !plan.PowerState.IsNull() {
		if err := r.service().SetState(ctx, id, plan.PowerState.ValueString()); err != nil {
			resp.Diagnostics.AddError("Failed to change VM power", err.Error())
			return
		}
		data.PowerState = plan.PowerState
	}

	if err := r.refresh(ctx, &data); err != nil {
		resp.Diagnostics.AddError("Failed to read VM after update", err.Error())
		return
	}

	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// copyCreateOnlyFields copies fields that are only used at order time from the
// plan into state. The portal does not return them, so after import or update
// they must come from the config to keep state consistent with the plan.
func copyCreateOnlyFields(data, plan *vmModel) {
	data.SSHUser = plan.SSHUser
	data.ConsolePassword = plan.ConsolePassword
	data.Cycle = plan.Cycle
	data.SelectOS = plan.SelectOS
	data.PromoCode = plan.PromoCode
	data.Description = plan.Description
	data.PayWithCreditCard = plan.PayWithCreditCard
	data.Timeouts = plan.Timeouts
}

func (r *vmResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data vmModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if !r.ready(&resp.Diagnostics) {
		return
	}

	timeout, diags := data.Timeouts.Delete(ctx, 10*time.Minute)
	resp.Diagnostics.Append(diags...)
	if resp.Diagnostics.HasError() {
		return
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	if err := r.service().DeleteVM(ctx, data.ID.ValueString()); err != nil && !api.IsNotFound(err) {
		resp.Diagnostics.AddError("Failed to delete VM", err.Error())
	}
}

func (r *vmResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if !accountIDRegex.MatchString(req.ID) {
		resp.Diagnostics.AddError(
			"Invalid id format",
			fmt.Sprintf("Import biznetgiocloud_neolite_vm with a numeric account_id, not %q.", req.ID),
		)
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// ModifyPlan blocks changes to fields that are only used at order time, to
// avoid hidden actions or a permanent diff.
func (r *vmResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.State.Raw.IsNull() || req.Config.Raw.IsNull() {
		return
	}

	var state, config vmModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}

	immutable := []struct {
		attr   string
		state  types.String
		config types.String
	}{
		{"cycle", state.Cycle, config.Cycle},
		{"select_os", state.SelectOS, config.SelectOS},
		{"ssh_and_console_user", state.SSHUser, config.SSHUser},
		{"console_password", state.ConsolePassword, config.ConsolePassword},
		{"promocode", state.PromoCode, config.PromoCode},
		// description is not blocked on purpose: the portal overwrites it with a
		// spec summary (e.g. "2,4,60,1") at order time, so imported state always
		// differs from the config. Update syncs it without an API call.
	}
	for _, field := range immutable {
		if field.state.IsNull() || field.config.IsNull() || field.config.IsUnknown() {
			continue
		}
		if field.config.Equal(field.state) {
			continue
		}
		resp.Diagnostics.AddAttributeError(
			path.Root(field.attr),
			"Attribute cannot be changed",
			fmt.Sprintf("%s is only read when ordering a VM. Create a new resource to change it; %q != %q.",
				field.attr, field.state.ValueString(), field.config.ValueString()),
		)
	}

	if !config.DiskSize.IsNull() && !state.DiskSize.IsNull() &&
		config.DiskSize.ValueInt64() < state.DiskSize.ValueInt64() {
		resp.Diagnostics.AddAttributeError(
			path.Root("disk_size"),
			"Disk can only be enlarged",
			fmt.Sprintf("The portal does not support disk shrinkage (%d GB -> %d GB).",
				state.DiskSize.ValueInt64(), config.DiskSize.ValueInt64()),
		)
	}
}

func (r *vmResource) ready(diags *diag.Diagnostics) bool {
	if r.client == nil {
		diags.AddError("Provider is not configured", "The provider was called before api_key was available.")
		return false
	}
	return true
}

func (r *vmResource) waitActive(ctx context.Context, accountID string) error {
	_, err := api.Wait(ctx, 10*time.Second,
		func(ctx context.Context) (api.Account, error) {
			account, err := r.service().Account(ctx, accountID)
			if api.IsNotFound(err) {
				return api.Account{Status: "pending"}, nil
			}
			return account, err
		},
		func(account api.Account) (api.State, string) {
			switch account.StatusNormal() {
			case "active":
				return api.Ready, account.Status
			case "suspended", "terminated":
				return api.Failed, account.Status
			default:
				return api.Pending, account.Status
			}
		},
	)
	return err
}

func (r *vmResource) refresh(ctx context.Context, data *vmModel) error {
	account, raw, err := r.service().AccountRaw(ctx, data.ID.ValueString())
	if err != nil {
		return err
	}

	data.Status = types.StringValue(account.Status)
	data.Domain = types.StringValue(account.Domain)
	data.IPAddress = types.StringValue(ipAddress(account.Domain, account.Extra.Address))
	data.NextDue = types.StringValue(account.NextDue)
	data.RecurringAmount = types.Int64Value(account.RecurringAmount.Int64())
	data.BillingCycle = types.StringValue(account.BillingCycle)
	data.ProductName = types.StringValue(account.ProductName)
	data.OSName = types.StringValue(account.Extra.OSName)
	data.Region = types.StringValue(account.Extra.Region)
	data.RegionLabel = types.StringValue(account.Extra.RegionLabel)
	data.CIUser = types.StringValue(account.Extra.CIUser)
	data.CIPassword = types.StringValue(account.Extra.CIPassword)
	data.LastInvoiceID = types.Int64Value(account.LastInvoice.ID.Int64())
	data.LastInvoiceStatus = types.StringValue(account.LastInvoice.Status)
	data.Raw = types.StringValue(api.Redact(raw))

	if account.Extra.Name != "" {
		data.VMName = types.StringValue(account.Extra.Name)
	}
	if gb, ok := account.DiskSizeGB(); ok && (data.DiskSize.IsNull() || data.DiskSize.IsUnknown()) {
		data.DiskSize = types.Int64Value(gb)
	}

	// For imported resources: fill in what we can so the next plan is clean.
	if data.Description.IsNull() {
		data.Description = types.StringValue(account.Description)
	}
	if data.Cycle.IsNull() {
		if cycle, ok := billingCycles[strings.ToLower(account.BillingCycle)]; ok {
			data.Cycle = types.StringValue(cycle)
		}
	}
	if data.SelectOS.IsNull() && account.Extra.OSName != "" {
		data.SelectOS = types.StringValue(account.Extra.OSName)
	}
	if data.ProductID.IsNull() && account.ProductID.Int64() != 0 {
		data.ProductID = types.Int64Value(account.ProductID.Int64())
	}
	if data.KeypairID.IsNull() && account.Extra.KeypairID.Int64() != 0 {
		data.KeypairID = types.Int64Value(account.Extra.KeypairID.Int64())
	}

	// vm-details may fail (a new VM or a VM that is down). These fields are
	// computed, so they still need known values for valid state.
	data.Uptime = orZero(data.Uptime)
	data.MaxDisk = orZero(data.MaxDisk)
	data.MaxMem = orZero(data.MaxMem)
	data.Mem = orZero(data.Mem)
	data.CPUs = orZero(data.CPUs)

	stats, err := r.service().VMStats(ctx, data.ID.ValueString())
	if err == nil {
		data.Uptime = types.Int64Value(stats.Uptime.Int64())
		data.MaxDisk = types.Int64Value(stats.MaxDisk.Int64())
		data.MaxMem = types.Int64Value(stats.MaxMem.Int64())
		data.Mem = types.Int64Value(stats.Mem.Int64())
		data.CPUs = types.Int64Value(stats.CPUs.Int64())
	}

	return nil
}

// orZero replaces an unknown or null value with 0.
func orZero(v types.Int64) types.Int64 {
	if v.IsNull() || v.IsUnknown() {
		return types.Int64Value(0)
	}
	return v
}

// ipAddress gets the IP from the domain if present, otherwise from extra_details.address,
// which holds CIDR notation. The portal often sends an empty domain but a set address.
func ipAddress(domain, address string) string {
	for _, candidate := range []string{domain, address} {
		candidate = strings.TrimSpace(candidate)
		if ip := net.ParseIP(candidate); ip != nil {
			return ip.String()
		}
		if ip, _, err := net.ParseCIDR(candidate); err == nil {
			return ip.String()
		}
	}
	return ""
}

func changed(a, b types.String) bool {
	return !a.IsNull() && !a.IsUnknown() && !a.Equal(b)
}

func changedInt(a, b types.Int64) bool {
	return !a.IsNull() && !a.IsUnknown() && !a.Equal(b)
}
