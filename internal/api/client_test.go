package api

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"
)

func newTestServer(t *testing.T, handler http.HandlerFunc) (*Client, *httptest.Server) {
	t.Helper()
	server := httptest.NewServer(handler)
	t.Cleanup(server.Close)
	return New(server.URL, "token-exists", time.Second), server
}

func TestDoUnwrapsEnvelope(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-token"); got != "token-exists" {
			t.Errorf("header x-token = %q", got)
		}
		io.WriteString(w, `{"success":true,"code":200,"data":[{"product_id":"740","name":"MS 4.2","options":{"cores":"2","memory":"4096"}}]}`)
	})

	products, err := c.Neolite().Products(context.Background())
	if err != nil {
		t.Fatalf("NeoliteProducts: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("products = %d, want 1", len(products))
	}
	if got := products[0].ProductID.Int64(); got != 740 {
		t.Errorf("product_id = %d, want 740", got)
	}
	if got := products[0].Options.Memory.Int64(); got != 4096 {
		t.Errorf("memory = %d, want 4096", got)
	}
}

func TestDoAcceptsBareArray(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `[{"vmid":100,"name":"ubuntu-22.04"}]`)
	})

	images, err := c.Neolite().OSList(context.Background(), 740)
	if err != nil {
		t.Fatalf("NeoliteOSList: %v", err)
	}
	if len(images) != 1 || images[0].Name != "ubuntu-22.04" {
		t.Fatalf("images = %+v", images)
	}
}

func TestSuccessFalseIsError(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		io.WriteString(w, `{"success":false,"code":400,"message":"quota exceeded"}`)
	})

	_, err := c.Neolite().Products(context.Background())
	if err == nil {
		t.Fatal("want error, got nil")
	}
	if !strings.Contains(err.Error(), "quota exceeded") {
		t.Errorf("error message = %q, want it to contain the envelope message", err)
	}
}

func TestRetriesServerError(t *testing.T) {
	calls := 0
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls < 3 {
			w.WriteHeader(http.StatusBadGateway)
			return
		}
		io.WriteString(w, `{"success":true,"data":{"account_id":"9001","order_id":"INV-1"}}`)
	})

	account, err := c.Neolite().Account(context.Background(), "9001")
	if err != nil {
		t.Fatalf("NeoliteAccount: %v", err)
	}
	if account.AccountID != "9001" {
		t.Errorf("account_id = %q", account.AccountID)
	}
	if calls != 3 {
		t.Errorf("request count = %d, want 3 (retry until success)", calls)
	}
}

func TestNotFoundClassification(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		io.WriteString(w, `{"detail":"not found"}`)
	})

	_, err := c.Neolite().Account(context.Background(), "1")
	if !IsNotFound(err) {
		t.Fatalf("IsNotFound(%v) = false, want true", err)
	}
}

func TestNotFoundInsideEnvelope(t *testing.T) {
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"success":false,"code":404,"message":"account not found"}`)
	})

	_, err := c.Neolite().Account(context.Background(), "1")
	if !IsNotFound(err) {
		t.Fatalf("IsNotFound(%v) = false, want true for code 404 in the envelope", err)
	}
}

func TestCreateVMRequestBody(t *testing.T) {
	var body map[string]any
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/neolites" {
			t.Errorf("request %s %s, want POST /neolites", r.Method, r.URL.Path)
		}
		json.NewDecoder(r.Body).Decode(&body)
		io.WriteString(w, `{"success":true,"data":{"account_id":"77","order_id":"INV-77"}}`)
	})

	order, err := c.Neolite().CreateVM(context.Background(), CreateVMRequest{
		ProductID:       740,
		Cycle:           "m",
		SelectOS:        "ubuntu-22.04",
		KeypairID:       12,
		VMName:          "rlwn-proxy",
		SSHUser:         "rlwnadmin",
		ConsolePassword: "Secret123",
		PayWithCC:       YesNo(true),
	})
	if err != nil {
		t.Fatalf("NeoliteCreate: %v", err)
	}
	if order.AccountID != "77" || order.OrderID != "INV-77" {
		t.Errorf("order = %+v", order)
	}
	if productID, ok := body["product_id"].(float64); !ok || productID != 740 {
		t.Errorf("product_id sent as %T %v, want number 740", body["product_id"], body["product_id"])
	}
	if body["pay_invoice_with_cc"] != "yes" {
		t.Errorf("pay_invoice_with_cc = %v, want \"yes\"", body["pay_invoice_with_cc"])
	}
}

func TestWaitUntilReady(t *testing.T) {
	calls := 0
	states := []string{"pending", "pending", "active"}

	deadline, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	account, err := Wait(deadline, time.Millisecond,
		func(context.Context) (Account, error) {
			status := states[calls]
			if calls < len(states)-1 {
				calls++
			}
			return Account{Status: status}, nil
		},
		func(a Account) (State, string) {
			if a.StatusNormal() == "active" {
				return Ready, a.Status
			}
			return Pending, a.Status
		},
	)
	if err != nil {
		t.Fatalf("Wait: %v", err)
	}
	if !account.ReadyForUse() {
		t.Errorf("account = %+v, want active", account)
	}
}

func TestRedactMasksSecrets(t *testing.T) {
	out := Redact([]byte(`{"ciuser":"admin","cipassword":"secret","extra_details":{"neosshkey_id":12},"token":"abc"}`))
	if !strings.Contains(out, `"cipassword":"***"`) {
		t.Errorf("cipassword was not masked: %s", out)
	}
	if strings.Contains(out, "secret") || strings.Contains(out, "\"abc\"") {
		t.Errorf("secret value still present: %s", out)
	}
	if !strings.Contains(out, `"neosshkey_id":12`) {
		t.Errorf("keypair id was masked too: %s", out)
	}
}

func TestLiteAndProUseDifferentPaths(t *testing.T) {
	var seen []string
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		seen = append(seen, r.Method+" "+r.URL.Path)
		switch {
		case r.Method == http.MethodPost && (r.URL.Path == "/neolites" || r.URL.Path == "/neolite-pros"):
			io.WriteString(w, `{"success":true,"data":{"account_id":"8801","order_id":"INV-8801"}}`)
		case r.Method == http.MethodPost && strings.HasSuffix(r.URL.Path, "/keypairs/"):
			io.WriteString(w, `{"success":true,"data":{"keypair_id":"4242","public_key":"ssh-ed25519 AAAA"}}`)
		default:
			io.WriteString(w, `{"success":true,"data":[]}`)
		}
	})

	ctx := context.Background()
	lite, pro := c.Neolite(), c.NeolitePro()

	for _, svc := range []*Service{lite, pro} {
		if _, err := svc.Products(ctx); err != nil {
			t.Fatalf("products %s: %v", svc.Prefix(), err)
		}
		if _, err := svc.OSList(ctx, 746); err != nil {
			t.Fatalf("os list %s: %v", svc.Prefix(), err)
		}
		if _, _, err := svc.KeypairCreate(ctx, "rlwn"); err != nil {
			t.Fatalf("keypair create %s: %v", svc.Prefix(), err)
		}
		if _, err := svc.CreateVM(ctx, CreateVMRequest{ProductID: 746, Cycle: "m", KeypairID: 4242}); err != nil {
			t.Fatalf("create vm %s: %v", svc.Prefix(), err)
		}
	}

	want := []string{
		"GET /neolites/products", "GET /neolites/products/746/oss", "POST /neolites/keypairs/", "POST /neolites",
		"GET /neolite-pros/products", "GET /neolite-pros/products/746/oss", "POST /neolite-pros/keypairs/", "POST /neolite-pros",
	}
	if !reflect.DeepEqual(seen, want) {
		t.Errorf("wrong paths:\n got %v\nwant %v", seen, want)
	}
}

func TestProUsesSamePayloadFields(t *testing.T) {
	var body map[string]any
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		json.NewDecoder(r.Body).Decode(&body)
		io.WriteString(w, `{"success":true,"data":{"account_id":"8801","order_id":"INV-8801"}}`)
	})

	if _, err := c.NeolitePro().CreateVM(context.Background(), CreateVMRequest{
		ProductID:       900,
		Cycle:           "m",
		SelectOS:        "rocky-9",
		KeypairID:       12,
		SSHUser:         "rlwnadmin",
		ConsolePassword: "Secret123",
		PayWithCC:       YesNo(false),
	}); err != nil {
		t.Fatalf("CreateVM pro: %v", err)
	}

	for _, key := range []string{"product_id", "cycle", "select_os", "keypair_id", "ssh_and_console_user", "console_password", "pay_invoice_with_cc"} {
		if body[key] == nil || body[key] == "" {
			t.Errorf("field %q is empty in pro body: %v", key, body)
		}
	}
	if body["pay_invoice_with_cc"] != "no" {
		t.Errorf("pay_invoice_with_cc = %v, want \"no\"", body["pay_invoice_with_cc"])
	}
}
