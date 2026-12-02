package api

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Service is one portal VM product line: NEO Lite or NEO Lite Pro.
// Both have the same payload shape; only the path prefix differs.
type Service struct {
	client *Client
	prefix string
}

// Neolite is NEO Lite (shared vCPU).
func (c *Client) Neolite() *Service { return &Service{client: c, prefix: "/neolites"} }

// NeolitePro is NEO Lite Pro (dedicated vCPU).
func (c *Client) NeolitePro() *Service { return &Service{client: c, prefix: "/neolite-pros"} }

// Prefix is the API path for this product line. The provider uses it in error messages.
func (s *Service) Prefix() string { return s.prefix }

// Product is one VM package.
type Product struct {
	ProductID    Num              `json:"product_id"`
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	CategoryID   Num              `json:"category_id"`
	CategoryName string           `json:"category_name"`
	Options      ProductOptions   `json:"options"`
	Billing      []ProductBilling `json:"billing"`
}

// ProductOptions are the technical specs of a package.
type ProductOptions struct {
	Type           string `json:"type"`
	Cores          Num    `json:"cores"`
	Memory         Num    `json:"memory"` // MB
	AllowDowngrade Num    `json:"allow_downgrade"`
}

// ProductBilling is the price of a package for one billing cycle.
type ProductBilling struct {
	Label string `json:"label"`
	Cycle string `json:"cycle"`
	Price Num    `json:"price"`
}

// OSImage is an OS template available for one package.
type OSImage struct {
	VMID   Num    `json:"vmid"`
	Node   string `json:"node"`
	Name   string `json:"name"`
	MaxMem Num    `json:"maxmem"`
	MaxCPU Num    `json:"maxcpu"`
}

// Order is the response from an endpoint that creates an invoice (create, change package,
// or resize disk).
type Order struct {
	AccountID string `json:"account_id"`
	OrderID   string `json:"order_id"`
}

// Account is a VM service as seen by the portal (WHMCS).
type Account struct {
	AccountID       string         `json:"account_id"`
	Domain          string         `json:"domain"`
	Status          string         `json:"status"`
	BillingCycle    string         `json:"billingcycle"`
	DateCreated     string         `json:"date_created"`
	NextDue         string         `json:"next_due"`
	RecurringAmount Num            `json:"recurring_amount"`
	ProductID       Num            `json:"product_id"`
	ProductName     string         `json:"product_name"`
	Description     string         `json:"description"`
	Extra           AccountExtras  `json:"extra_details"`
	LastInvoice     AccountInvoice `json:"last_invoice"`
}

// AccountExtras are service fields stored by the portal in extra_details.
type AccountExtras struct {
	Address     string `json:"address"` // Public IP in CIDR notation, e.g. 139.190.97.252/21
	Region      string `json:"region"`
	RegionLabel string `json:"region_label"`
	Description string `json:"description"`
	Name        string `json:"name"`
	TenantID    string `json:"tenant_id"`
	CIUser      string `json:"ciuser"`
	CIPassword  string `json:"cipassword"`
	OSName      string `json:"osname"`
	DiskSize    string `json:"disk_size"`
	KeypairID   Num    `json:"neosshkey_id"`
	SSHKeys     string `json:"sshkeys"`
}

// AccountInvoice is a summary of the last invoice for a service.
type AccountInvoice struct {
	ID          Num    `json:"id"`
	PaidID      Num    `json:"paid_id"`
	Status      string `json:"status"`
	Date        string `json:"date"`
	Duedate     string `json:"duedate"`
	Paybefore   string `json:"paybefore"`
	Datepaid    string `json:"datepaid"`
	InvoiceType string `json:"invoice_type"`
}

// UnmarshalJSON accepts the last_invoice shapes used by the portal: an object,
// but also false, null, or [] when the service has no invoice yet.
func (a *AccountInvoice) UnmarshalJSON(b []byte) error {
	var probe any
	if err := json.Unmarshal(b, &probe); err != nil {
		return err
	}
	if _, ok := probe.(map[string]any); !ok {
		return nil
	}
	type invoice AccountInvoice
	var decoded invoice
	if err := json.Unmarshal(b, &decoded); err != nil {
		return err
	}
	*a = AccountInvoice(decoded)
	return nil
}

// VMStats comes from {prefix}/accounts/{id}/vm-details (Proxmox).
type VMStats struct {
	VMID    Num    `json:"vmid"`
	Name    string `json:"name"`
	Status  string `json:"status"`
	Uptime  Num    `json:"uptime"`
	MaxDisk Num    `json:"maxdisk"`
	MaxMem  Num    `json:"maxmem"`
	Mem     Num    `json:"mem"`
	CPUs    Num    `json:"cpus"`
}

// Keypair is an SSH key in the pool of one product line.
type Keypair struct {
	KeypairID   Num    `json:"keypair_id"`
	NeosshkeyID Num    `json:"neosshkey_id"`
	Name        string `json:"name"`
	PublicKey   string `json:"public_key"`
}

// ID gets keypair_id from the create response (keypair_id) and also from
// other endpoints that use neosshkey_id.
func (k Keypair) ID() Num {
	if k.KeypairID.Bool() {
		return k.KeypairID
	}
	return k.NeosshkeyID
}

// CreateVMRequest is the body of POST {prefix}.
type CreateVMRequest struct {
	ProductID       int64  `json:"product_id"`
	Cycle           string `json:"cycle"`
	SelectOS        string `json:"select_os"`
	KeypairID       int64  `json:"keypair_id"`
	VMName          string `json:"vm_name,omitempty"`
	Description     string `json:"description,omitempty"`
	SSHUser         string `json:"ssh_and_console_user"`
	ConsolePassword string `json:"console_password"`
	PromoCode       string `json:"promocode,omitempty"`
	PayWithCC       string `json:"pay_invoice_with_cc,omitempty"` // yes | no
}

// ChangePackageRequest is the body of POST {prefix}/accounts/{id}/change-package.
type ChangePackageRequest struct {
	NewProductID int64  `json:"new_product_id"`
	PayWithCC    string `json:"pay_invoice_with_cc,omitempty"`
}

// ResizeDiskRequest is the body of PUT {prefix}/accounts/{id}/storage.
type ResizeDiskRequest struct {
	DiskSize  int64  `json:"disk_size"`
	PayWithCC string `json:"pay_invoice_with_cc,omitempty"`
}

// StatusNormal lowercases the value because the portal is not consistent ("Active"/"active").
func (a Account) StatusNormal() string { return strings.ToLower(strings.TrimSpace(a.Status)) }

// ReadyForUse means the VM is active.
func (a Account) ReadyForUse() bool { return a.StatusNormal() == "active" }

// DiskSizeGB parses extra_details.disk_size, which sometimes includes a unit.
func (a Account) DiskSizeGB() (int64, bool) {
	raw := strings.TrimSpace(a.Extra.DiskSize)
	if raw == "" {
		return 0, false
	}
	digits := strings.TrimRight(raw, "gGbB mMiI")
	parts := strings.Fields(digits)
	if len(parts) > 1 {
		digits = parts[0]
	}
	var n Num
	if err := n.UnmarshalJSON([]byte(`"` + digits + `"`)); err != nil {
		return 0, false
	}
	return n.Int64(), true
}

// YesNo converts a bool to the "yes"/"no" enum used by the portal.
func YesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// Products returns the list of packages, sorted by product_id.
func (s *Service) Products(ctx context.Context) ([]Product, error) {
	var out []Product
	if err := s.client.Do(ctx, "GET", s.prefix+"/products", nil, &out); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProductID < out[j].ProductID })
	return out, nil
}

// OSList returns the OS templates for one package.
func (s *Service) OSList(ctx context.Context, productID int64) ([]OSImage, error) {
	var out []OSImage
	path := fmt.Sprintf("%s/products/%d/oss", s.prefix, productID)
	if err := s.client.Do(ctx, "GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Keypairs lists the keypairs in this product line.
func (s *Service) Keypairs(ctx context.Context) ([]Keypair, error) {
	var out []Keypair
	if err := s.client.Do(ctx, "GET", s.prefix+"/keypairs/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// KeypairCreate creates a keypair. The private key appears only in this response, and
// its field name is undocumented, so the raw body is returned as well.
func (s *Service) KeypairCreate(ctx context.Context, name string) (Keypair, []byte, error) {
	var out Keypair
	raw, err := s.client.DoRaw(ctx, "POST", s.prefix+"/keypairs/", map[string]string{"name": name}, &out)
	if err != nil {
		return Keypair{}, raw, err
	}
	if !out.ID().Bool() {
		return out, raw, fmt.Errorf("biznetgio: create keypair response has no keypair_id/neosshkey_id: %s", Redact(raw))
	}
	return out, raw, nil
}

// KeypairDelete deletes a keypair.
func (s *Service) KeypairDelete(ctx context.Context, keypairID int64) error {
	return s.client.Do(ctx, "DELETE", fmt.Sprintf("%s/keypairs/%d", s.prefix, keypairID), nil, nil)
}

// CreateVM orders a VM. The portal returns an order, not a VM object.
func (s *Service) CreateVM(ctx context.Context, req CreateVMRequest) (Order, error) {
	var out Order
	if err := s.client.Do(ctx, "POST", s.prefix, req, &out); err != nil {
		return Order{}, err
	}
	if out.AccountID == "" {
		return out, fmt.Errorf("biznetgio: create VM response has no account_id (order_id=%q)", out.OrderID)
	}
	return out, nil
}

// Account reads one service.
func (s *Service) Account(ctx context.Context, accountID string) (Account, error) {
	account, _, err := s.AccountRaw(ctx, accountID)
	return account, err
}

// AccountRaw is like Account but also returns the raw body for the raw attribute.
func (s *Service) AccountRaw(ctx context.Context, accountID string) (Account, []byte, error) {
	var out Account
	raw, err := s.client.DoRaw(ctx, "GET", s.prefix+"/accounts/"+accountID, nil, &out)
	if err != nil {
		return Account{}, raw, err
	}
	return out, raw, nil
}

// Accounts lists all services in this product line.
func (s *Service) Accounts(ctx context.Context) ([]Account, error) {
	var out []Account
	if err := s.client.Do(ctx, "GET", s.prefix+"/accounts", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// VMStats reads runtime statistics. Failure here is common (a new VM or a stopped
// VM), so callers may ignore the error.
func (s *Service) VMStats(ctx context.Context, accountID string) (VMStats, error) {
	var out VMStats
	if err := s.client.Do(ctx, "GET", s.prefix+"/accounts/"+accountID+"/vm-details", nil, &out); err != nil {
		return VMStats{}, err
	}
	return out, nil
}

// DeleteVM deletes a VM and its disk.
func (s *Service) DeleteVM(ctx context.Context, accountID string) error {
	return s.client.Do(ctx, "DELETE", s.prefix+"/"+accountID, nil, nil)
}

// SetState runs a power action: start, stop, suspend, resume, shutdown, or reset.
func (s *Service) SetState(ctx context.Context, accountID, state string) error {
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/vm-state/"+state, nil, nil)
}

// Rename changes the VM name.
func (s *Service) Rename(ctx context.Context, accountID, name string) error {
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/change-vm-name", map[string]string{"name": name}, nil)
}

// AssignKeypair changes the VM keypair.
func (s *Service) AssignKeypair(ctx context.Context, accountID string, keypairID int64) error {
	body := map[string]int64{"keypair_id": keypairID}
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/keypair", body, nil)
}

// Rebuild reinstalls the OS. It erases the disk.
func (s *Service) Rebuild(ctx context.Context, accountID, os string) error {
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/rebuild", map[string]string{"select_os": os}, nil)
}

// ChangePackage moves the VM to another package.
func (s *Service) ChangePackage(ctx context.Context, accountID string, req ChangePackageRequest) (Order, error) {
	var out Order
	path := s.prefix + "/accounts/" + accountID + "/change-package"
	if err := s.client.Do(ctx, "POST", path, req, &out); err != nil {
		return Order{}, err
	}
	return out, nil
}

// ResizeDisk increases disk capacity (absolute GB, cannot go down).
func (s *Service) ResizeDisk(ctx context.Context, accountID string, req ResizeDiskRequest) (Order, error) {
	var out Order
	path := s.prefix + "/accounts/" + accountID + "/storage"
	if err := s.client.Do(ctx, "PUT", path, req, &out); err != nil {
		return Order{}, err
	}
	return out, nil
}
