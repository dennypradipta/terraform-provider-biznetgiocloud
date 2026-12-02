package api

import (
	"context"
	"io"
	"net/http"
	"testing"
)

func TestAccountLastInvoiceAcceptsSeveralShapes(t *testing.T) {
	for _, tc := range []struct {
		name       string
		invoice    string
		wantID     int64
		wantStatus string
	}{
		{name: "bool false", invoice: `false`},
		{name: "null", invoice: `null`},
		{name: "empty array", invoice: `[]`},
		{
			name:       "object",
			invoice:    `{"id":"123","status":"Paid","duedate":"2027-01-02"}`,
			wantID:     123,
			wantStatus: "Paid",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				io.WriteString(w, `{"success":true,"code":200,"data":{"account_id":"1543236","status":"Active","last_invoice":`+tc.invoice+`}}`)
			})

			got, err := c.Neolite().Account(context.Background(), "1543236")
			if err != nil {
				t.Fatalf("Account: %v", err)
			}
			if got.Status != "Active" {
				t.Errorf("status = %q, ingin Active", got.Status)
			}
			if id := got.LastInvoice.ID.Int64(); id != tc.wantID {
				t.Errorf("last_invoice.id = %d, ingin %d", id, tc.wantID)
			}
			if status := got.LastInvoice.Status; status != tc.wantStatus {
				t.Errorf("last_invoice.status = %q, ingin %q", status, tc.wantStatus)
			}
		})
	}
}
