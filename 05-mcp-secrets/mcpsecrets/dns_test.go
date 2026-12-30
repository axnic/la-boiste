package main

import (
	"context"
	"net"
	"testing"
	"time"
)

// TestDNSLogger checks the minimal DNS server of T17 with the Go resolver:
// the name is recorded and an A query gets the fixed address.
func TestDNSLogger(t *testing.T) {
	d, err := startDNSLogger()
	if err != nil {
		t.Fatal(err)
	}
	defer d.Close()
	r := &net.Resolver{PreferGo: true, Dial: func(ctx context.Context, _, _ string) (net.Conn, error) {
		return (&net.Dialer{Timeout: time.Second}).DialContext(ctx, "udp", d.conn.LocalAddr().String())
	}}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	ips, err := r.LookupIP(ctx, "ip4", "Lbx-1.Example.COM")
	if err != nil || len(ips) != 1 || ips[0].String() != "93.184.215.14" {
		t.Fatalf("lookup: %v %v", ips, err)
	}
	if !d.Wait("lbx-1.example.com", time.Second) {
		t.Fatalf("name not recorded: %q", d.Names())
	}
}
