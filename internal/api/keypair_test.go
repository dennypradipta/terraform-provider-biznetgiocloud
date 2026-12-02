package api

import (
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestKeypairCreateAcceptsBothIDFields(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   string
		wantID int64
	}{
		{
			name:   "keypair_id",
			data:   `{"keypair_id":"4242","name":"rlwn","public_key":"ssh-rsa AAA"}`,
			wantID: 4242,
		},
		{
			name:   "neosshkey_id",
			data:   `{"neosshkey_id":"326076","name":"rlwn","public_key":"ssh-rsa AAA"}`,
			wantID: 326076,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/neolites/keypairs/" {
					t.Errorf("request = %s %s", r.Method, r.URL.Path)
				}
				io.WriteString(w, `{"success":true,"code":200,"data":`+tc.data+`}`)
			})

			got, _, err := c.Neolite().KeypairCreate(context.Background(), "rlwn")
			if err != nil {
				t.Fatalf("KeypairCreate: %v", err)
			}
			if id := got.ID().Int64(); id != tc.wantID {
				t.Errorf("keypair id = %d, want %d", id, tc.wantID)
			}
		})
	}
}

func TestKeypairCreateErrorDoesNotLeakPrivateKey(t *testing.T) {
	const secret = "RAHASIAPRIVATEKEY123"
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"success":true,"code":200,"data":{"name":"rlwn","private_key":"`+secret+`"}}`)
	})

	_, _, err := c.Neolite().KeypairCreate(context.Background(), "rlwn")
	if err == nil {
		t.Fatal("want error because keypair_id is missing, got nil")
	}
	if strings.Contains(err.Error(), secret) {
		t.Errorf("private key leaked in error message: %s", err)
	}
}
