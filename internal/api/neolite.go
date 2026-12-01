package api

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Product adalah satu paket NEO Lite dari /neolites/products.
type Product struct {
	ProductID    Num              `json:"product_id"`
	Name         string           `json:"name"`
	Description  string           `json:"description"`
	CategoryID   Num              `json:"category_id"`
	CategoryName string           `json:"category_name"`
	Options      ProductOptions   `json:"options"`
	Billing      []ProductBilling `json:"billing"`
}

// ProductOptions adalah spek teknis sebuah paket.
type ProductOptions struct {
	Type           string `json:"type"`
	Cores          Num    `json:"cores"`
	Memory         Num    `json:"memory"` // MB
	AllowDowngrade Num    `json:"allow_downgrade"`
}

// ProductBilling adalah harga sebuah paket per siklus.
type ProductBilling struct {
	Label string `json:"label"`
	Cycle string `json:"cycle"`
	Price Num    `json:"price"`
}

// OSImage adalah template OS yang tersedia untuk satu paket.
type OSImage struct {
	VMID   Num    `json:"vmid"`
	Node   string `json:"node"`
	Name   string `json:"name"`
	MaxMem Num    `json:"maxmem"`
	MaxCPU Num    `json:"maxcpu"`
}

// Order adalah response endpoint yang membuat invoice (create, ganti paket,
// resize disk).
type Order struct {
	AccountID string `json:"account_id"`
	OrderID   string `json:"order_id"`
}

// Account adalah service NEO Lite seperti dilihat portal (WHMCS).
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

// AccountExtras adalah field layanan yang disimpan portal di extra_details.
type AccountExtras struct {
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

// AccountInvoice ringkasan invoice terakhir sebuah service.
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

// VMStats datang dari /neolites/accounts/{id}/vm-details (Proxmox).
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

// Keypair adalah SSH key di pool NEO Lite.
type Keypair struct {
	KeypairID Num    `json:"keypair_id"`
	Name      string `json:"name"`
	PublicKey string `json:"public_key"`
}

// StatusNormal di-lowercase karena portal tidak konsisten ("Active"/"active").
func (a Account) StatusNormal() string { return strings.ToLower(strings.TrimSpace(a.Status)) }

// ReadyForUse berarti VM sudah aktif.
func (a Account) ReadyForUse() bool { return a.StatusNormal() == "active" }

// DiskSizeGB mengurai extra_details.disk_size yang kadang membawa satuan.
func (a Account) DiskSizeGB() (int64, bool) {
	raw := strings.TrimSpace(a.Extra.DiskSize)
	if raw == "" {
		return 0, false
	}
	digits := strings.TrimRight(raw, "gGbB mMiI")
	var n Num
	if err := json.Unmarshal([]byte(`"`+digits+`"`), &n); err != nil {
		return 0, false
	}
	return n.Int64(), true
}

// CreateVMRequest adalah body POST /neolites.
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

// ChangePackageRequest adalah body POST /neolites/accounts/{id}/change-package.
type ChangePackageRequest struct {
	NewProductID int64  `json:"new_product_id"`
	PayWithCC    string `json:"pay_invoice_with_cc,omitempty"`
}

// ResizeDiskRequest adalah body PUT /neolites/accounts/{id}/storage.
type ResizeDiskRequest struct {
	DiskSize  int64  `json:"disk_size"`
	PayWithCC string `json:"pay_invoice_with_cc,omitempty"`
}

// YesNo merapikan bool ke enum "yes"/"no" yang dipakai portal.
func YesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// NeoliteProducts mengembalikan daftar paket NEO Lite.
func (c *Client) NeoliteProducts(ctx context.Context) ([]Product, error) {
	var out []Product
	if err := c.Do(ctx, "GET", "/neolites/products", nil, &out); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProductID < out[j].ProductID })
	return out, nil
}

// NeoliteOSList mengembalikan template OS untuk satu paket.
func (c *Client) NeoliteOSList(ctx context.Context, productID int64) ([]OSImage, error) {
	var out []OSImage
	path := fmt.Sprintf("/neolites/products/%d/oss", productID)
	if err := c.Do(ctx, "GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// NeoliteKeypairs daftar keypair yang sudah ada.
func (c *Client) NeoliteKeypairs(ctx context.Context) ([]Keypair, error) {
	var out []Keypair
	if err := c.Do(ctx, "GET", "/neolites/keypairs/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// NeoliteKeypairCreate membuat keypair. Private key hanya muncul di response
// ini dan nama field-nya tidak terdokumentasi, jadi body mentah ikut
// dikembalikan.
func (c *Client) NeoliteKeypairCreate(ctx context.Context, name string) (Keypair, []byte, error) {
	var out Keypair
	raw, err := c.DoRaw(ctx, "POST", "/neolites/keypairs/", map[string]string{"name": name}, &out)
	if err != nil {
		return Keypair{}, raw, err
	}
	if out.KeypairID == 0 {
		return out, raw, fmt.Errorf("biznetgio: response create keypair tanpa keypair_id: %s", raw)
	}
	return out, raw, nil
}

// NeoliteKeypairDelete menghapus keypair.
func (c *Client) NeoliteKeypairDelete(ctx context.Context, keypairID int64) error {
	return c.Do(ctx, "DELETE", fmt.Sprintf("/neolites/keypairs/%d", keypairID), nil, nil)
}

// NeoliteCreate memesan VM. Portal membalik order, bukan objek VM.
func (c *Client) NeoliteCreate(ctx context.Context, req CreateVMRequest) (Order, error) {
	var out Order
	if err := c.Do(ctx, "POST", "/neolites", req, &out); err != nil {
		return Order{}, err
	}
	if out.AccountID == "" {
		return out, fmt.Errorf("biznetgio: response create VM tanpa account_id (order_id=%q)", out.OrderID)
	}
	return out, nil
}

// NeoliteAccount membaca satu service.
func (c *Client) NeoliteAccount(ctx context.Context, accountID string) (Account, error) {
	account, _, err := c.NeoliteAccountRaw(ctx, accountID)
	return account, err
}

// NeoliteAccountRaw seperti NeoliteAccount tapi mengembalikan body mentah,
// untuk atribut `raw` di provider.
func (c *Client) NeoliteAccountRaw(ctx context.Context, accountID string) (Account, []byte, error) {
	var out Account
	raw, err := c.DoRaw(ctx, "GET", "/neolites/accounts/"+accountID, nil, &out)
	if err != nil {
		return Account{}, raw, err
	}
	return out, raw, nil
}

// NeoliteAccounts daftar semua service NEO Lite.
func (c *Client) NeoliteAccounts(ctx context.Context) ([]Account, error) {
	var out []Account
	if err := c.Do(ctx, "GET", "/neolites/accounts", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// NeoliteVMStats membaca statistik runtime VM. Gagal bukan masalah besar:
// field ini cuma pelengkap, jadi pemanggil boleh mengabaikan errornya.
func (c *Client) NeoliteVMStats(ctx context.Context, accountID string) (VMStats, error) {
	var out VMStats
	if err := c.Do(ctx, "GET", "/neolites/accounts/"+accountID+"/vm-details", nil, &out); err != nil {
		return VMStats{}, err
	}
	return out, nil
}

// NeoliteDelete menghapus VM.
func (c *Client) NeoliteDelete(ctx context.Context, accountID string) error {
	return c.Do(ctx, "DELETE", "/neolites/"+accountID, nil, nil)
}

// NeoliteSetState menjalankan aksi daya: start|stop|suspend|resume|shutdown|reset.
func (c *Client) NeoliteSetState(ctx context.Context, accountID, state string) error {
	return c.Do(ctx, "PUT", "/neolites/accounts/"+accountID+"/vm-state/"+state, nil, nil)
}

// NeoliteRename mengganti nama VM.
func (c *Client) NeoliteRename(ctx context.Context, accountID, name string) error {
	body := map[string]string{"name": name}
	return c.Do(ctx, "PUT", "/neolites/accounts/"+accountID+"/change-vm-name", body, nil)
}

// NeoliteAssignKeypair mengganti keypair VM.
func (c *Client) NeoliteAssignKeypair(ctx context.Context, accountID string, keypairID int64) error {
	body := map[string]int64{"keypair_id": keypairID}
	return c.Do(ctx, "PUT", "/neolites/accounts/"+accountID+"/keypair", body, nil)
}

// NeoliteRebuild memasang ulang OS (menghapus isi disk).
func (c *Client) NeoliteRebuild(ctx context.Context, accountID, os string) error {
	body := map[string]string{"select_os": os}
	return c.Do(ctx, "PUT", "/neolites/accounts/"+accountID+"/rebuild", body, nil)
}

// NeoliteChangePackage pindah paket.
func (c *Client) NeoliteChangePackage(ctx context.Context, accountID string, req ChangePackageRequest) (Order, error) {
	var out Order
	path := "/neolites/accounts/" + accountID + "/change-package"
	if err := c.Do(ctx, "POST", path, req, &out); err != nil {
		return Order{}, err
	}
	return out, nil
}

// NeoliteResizeDisk menambah kapasitas disk (absolute GB, hanya bisa naik).
func (c *Client) NeoliteResizeDisk(ctx context.Context, accountID string, req ResizeDiskRequest) (Order, error) {
	var out Order
	path := "/neolites/accounts/" + accountID + "/storage"
	if err := c.Do(ctx, "PUT", path, req, &out); err != nil {
		return Order{}, err
	}
	return out, nil
}
