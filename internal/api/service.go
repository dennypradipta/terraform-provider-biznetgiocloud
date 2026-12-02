package api

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

// Service adalah satu lini VM portal: NEO Lite atau NEO Lite Pro.
// Dua duanya punya bentuk payload yang sama, hanya beda prefix path.
type Service struct {
	client *Client
	prefix string
}

// Neolite adalah NEO Lite (shared vCPU).
func (c *Client) Neolite() *Service { return &Service{client: c, prefix: "/neolites"} }

// NeolitePro adalah NEO Lite Pro (dedicated vCPU).
func (c *Client) NeolitePro() *Service { return &Service{client: c, prefix: "/neolite-pros"} }

// Prefix adalah path API lini ini, dipakai provider untuk pesan error.
func (s *Service) Prefix() string { return s.prefix }

// Product adalah satu paket VM.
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

// Account adalah service VM seperti dilihat portal (WHMCS).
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
	Address     string `json:"address"` // IP publik dalam notasi CIDR, mis. 139.190.97.252/21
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

// UnmarshalJSON menerima bentuk last_invoice yang dipakai portal: objek,
// tapi juga false / null / [] kalau service belum punya invoice.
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

// VMStats datang dari {prefix}/accounts/{id}/vm-details (Proxmox).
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

// Keypair adalah SSH key di pool satu lini produk.
type Keypair struct {
	KeypairID   Num    `json:"keypair_id"`
	NeosshkeyID Num    `json:"neosshkey_id"`
	Name        string `json:"name"`
	PublicKey   string `json:"public_key"`
}

// ID mengambil keypair_id dari response create (keypair_id) maupun dari
// endpoint lain yang memakai neosshkey_id.
func (k Keypair) ID() Num {
	if k.KeypairID.Bool() {
		return k.KeypairID
	}
	return k.NeosshkeyID
}

// CreateVMRequest adalah body POST {prefix}.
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

// ChangePackageRequest adalah body POST {prefix}/accounts/{id}/change-package.
type ChangePackageRequest struct {
	NewProductID int64  `json:"new_product_id"`
	PayWithCC    string `json:"pay_invoice_with_cc,omitempty"`
}

// ResizeDiskRequest adalah body PUT {prefix}/accounts/{id}/storage.
type ResizeDiskRequest struct {
	DiskSize  int64  `json:"disk_size"`
	PayWithCC string `json:"pay_invoice_with_cc,omitempty"`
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

// YesNo merapikan bool ke enum "yes"/"no" yang dipakai portal.
func YesNo(v bool) string {
	if v {
		return "yes"
	}
	return "no"
}

// Products mengembalikan daftar paket, terurut product_id.
func (s *Service) Products(ctx context.Context) ([]Product, error) {
	var out []Product
	if err := s.client.Do(ctx, "GET", s.prefix+"/products", nil, &out); err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ProductID < out[j].ProductID })
	return out, nil
}

// OSList mengembalikan template OS untuk satu paket.
func (s *Service) OSList(ctx context.Context, productID int64) ([]OSImage, error) {
	var out []OSImage
	path := fmt.Sprintf("%s/products/%d/oss", s.prefix, productID)
	if err := s.client.Do(ctx, "GET", path, nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Keypairs daftar keypair di lini ini.
func (s *Service) Keypairs(ctx context.Context) ([]Keypair, error) {
	var out []Keypair
	if err := s.client.Do(ctx, "GET", s.prefix+"/keypairs/", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// KeypairCreate membuat keypair. Private key hanya muncul di response ini dan
// nama fieldnya tidak terdokumentasi, jadi body mentah ikut dikembalikan.
func (s *Service) KeypairCreate(ctx context.Context, name string) (Keypair, []byte, error) {
	var out Keypair
	raw, err := s.client.DoRaw(ctx, "POST", s.prefix+"/keypairs/", map[string]string{"name": name}, &out)
	if err != nil {
		return Keypair{}, raw, err
	}
	if !out.ID().Bool() {
		return out, raw, fmt.Errorf("biznetgio: response create keypair tanpa keypair_id/neosshkey_id: %s", Redact(raw))
	}
	return out, raw, nil
}

// KeypairDelete menghapus keypair.
func (s *Service) KeypairDelete(ctx context.Context, keypairID int64) error {
	return s.client.Do(ctx, "DELETE", fmt.Sprintf("%s/keypairs/%d", s.prefix, keypairID), nil, nil)
}

// CreateVM memesan VM. Portal membalik order, bukan objek VM.
func (s *Service) CreateVM(ctx context.Context, req CreateVMRequest) (Order, error) {
	var out Order
	if err := s.client.Do(ctx, "POST", s.prefix, req, &out); err != nil {
		return Order{}, err
	}
	if out.AccountID == "" {
		return out, fmt.Errorf("biznetgio: response create VM tanpa account_id (order_id=%q)", out.OrderID)
	}
	return out, nil
}

// Account membaca satu service.
func (s *Service) Account(ctx context.Context, accountID string) (Account, error) {
	account, _, err := s.AccountRaw(ctx, accountID)
	return account, err
}

// AccountRaw seperti Account tapi mengembalikan body mentah untuk atribut raw.
func (s *Service) AccountRaw(ctx context.Context, accountID string) (Account, []byte, error) {
	var out Account
	raw, err := s.client.DoRaw(ctx, "GET", s.prefix+"/accounts/"+accountID, nil, &out)
	if err != nil {
		return Account{}, raw, err
	}
	return out, raw, nil
}

// Accounts daftar semua service di lini ini.
func (s *Service) Accounts(ctx context.Context) ([]Account, error) {
	var out []Account
	if err := s.client.Do(ctx, "GET", s.prefix+"/accounts", nil, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// VMStats membaca statistik runtime. Gagal di sini biasa terjadi (VM baru dibuat
// atau sedang mati), jadi pemanggil boleh mengabaikan errornya.
func (s *Service) VMStats(ctx context.Context, accountID string) (VMStats, error) {
	var out VMStats
	if err := s.client.Do(ctx, "GET", s.prefix+"/accounts/"+accountID+"/vm-details", nil, &out); err != nil {
		return VMStats{}, err
	}
	return out, nil
}

// DeleteVM menghapus VM beserta disknya.
func (s *Service) DeleteVM(ctx context.Context, accountID string) error {
	return s.client.Do(ctx, "DELETE", s.prefix+"/"+accountID, nil, nil)
}

// SetState menjalankan aksi daya: start, stop, suspend, resume, shutdown, reset.
func (s *Service) SetState(ctx context.Context, accountID, state string) error {
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/vm-state/"+state, nil, nil)
}

// Rename mengganti nama VM.
func (s *Service) Rename(ctx context.Context, accountID, name string) error {
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/change-vm-name", map[string]string{"name": name}, nil)
}

// AssignKeypair mengganti keypair VM.
func (s *Service) AssignKeypair(ctx context.Context, accountID string, keypairID int64) error {
	body := map[string]int64{"keypair_id": keypairID}
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/keypair", body, nil)
}

// Rebuild memasang ulang OS. Menghapus isi disk.
func (s *Service) Rebuild(ctx context.Context, accountID, os string) error {
	return s.client.Do(ctx, "PUT", s.prefix+"/accounts/"+accountID+"/rebuild", map[string]string{"select_os": os}, nil)
}

// ChangePackage pindah paket.
func (s *Service) ChangePackage(ctx context.Context, accountID string, req ChangePackageRequest) (Order, error) {
	var out Order
	path := s.prefix + "/accounts/" + accountID + "/change-package"
	if err := s.client.Do(ctx, "POST", path, req, &out); err != nil {
		return Order{}, err
	}
	return out, nil
}

// ResizeDisk menambah kapasitas disk (GB absolut, hanya bisa naik).
func (s *Service) ResizeDisk(ctx context.Context, accountID string, req ResizeDiskRequest) (Order, error) {
	var out Order
	path := s.prefix + "/accounts/" + accountID + "/storage"
	if err := s.client.Do(ctx, "PUT", path, req, &out); err != nil {
		return Order{}, err
	}
	return out, nil
}
