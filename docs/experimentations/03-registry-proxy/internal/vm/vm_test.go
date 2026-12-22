package vm

import "testing"

func TestParseGateway(t *testing.T) {
	route := "Iface\tDestination\tGateway\tFlags\neth0\t00000000\tXYZ\t0003\n"
	if _, err := parseGateway(route); err == nil {
		t.Error("want an error on a bad gateway")
	}
	route = "Iface\tDestination\tGateway\tFlags\neth0\t00000000\t050010AC\t0003\neth0\t0000 10AC\t00000000\t0000\n"
	if gw, err := parseGateway(route); err != nil || gw != "172.16.0.5" {
		t.Errorf("gw=%q err=%v", gw, err)
	}
	if _, err := parseGateway("Iface\tDestination\tGateway\n"); err == nil {
		t.Error("want an error without default route")
	}
}
