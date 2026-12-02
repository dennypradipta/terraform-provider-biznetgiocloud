package api

import (
	"context"
	"io"
	"net/http"
	"testing"
	"time"
)

func dropConnection(w http.ResponseWriter) {
	hj, ok := w.(http.Hijacker)
	if !ok {
		panic("server tidak mendukung hijack")
	}
	conn, _, err := hj.Hijack()
	if err != nil {
		panic(err)
	}
	conn.Close()
}

func TestGetRetriesTransportError(t *testing.T) {
	calls := 0
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		if calls == 1 {
			dropConnection(w)
			return
		}
		io.WriteString(w, `{"success":true,"data":[{"product_id":"740"}]}`)
	})

	products, err := c.Neolite().Products(context.Background())
	if err != nil {
		t.Fatalf("Products: %v", err)
	}
	if len(products) != 1 {
		t.Fatalf("products = %d, ingin 1", len(products))
	}
	if calls != 2 {
		t.Errorf("request = %d, ingin 2 (satu retry)", calls)
	}
}

func TestCreateDoesNotRetryTransportError(t *testing.T) {
	calls := 0
	c, _ := newTestServer(t, func(w http.ResponseWriter, r *http.Request) {
		calls++
		dropConnection(w)
	})

	if _, _, err := c.Neolite().KeypairCreate(context.Background(), "rlwn"); err == nil {
		t.Fatal("ingin error, dapat nil")
	}
	if calls != 1 {
		t.Errorf("POST keypair dikirim %d kali, ingin 1 (jangan order dobel)", calls)
	}
}

func TestTLSHandshakeTimeoutFollowsConfig(t *testing.T) {
	c := New("", "token", 90*time.Second)
	transport, ok := c.HTTP.Transport.(*http.Transport)
	if !ok {
		t.Fatalf("transport = %T, ingin *http.Transport", c.HTTP.Transport)
	}
	if got := transport.TLSHandshakeTimeout; got != 90*time.Second {
		t.Errorf("TLSHandshakeTimeout = %s, ingin 90s", got)
	}
}
