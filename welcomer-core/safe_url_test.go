package welcomer

import (
	"net"
	"testing"
)

func TestIsPublicIPAddress(t *testing.T) {
	tests := []struct {
		name string
		ip   string
		want bool
	}{
		{name: "public IPv4", ip: "8.8.8.8", want: true},
		{name: "public IPv6", ip: "2606:4700:4700::1111", want: true},
		{name: "private IPv4", ip: "192.168.1.1"},
		{name: "loopback IPv4", ip: "127.0.0.1"},
		{name: "link-local IPv4", ip: "169.254.1.1"},
		{name: "documentation IPv4", ip: "203.0.113.1"},
		{name: "multicast IPv4", ip: "224.0.0.1"},
		{name: "unique local IPv6", ip: "fd00::1"},
		{name: "loopback IPv6", ip: "::1"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := IsPublicIPAddress(net.ParseIP(test.ip)); got != test.want {
				t.Errorf("IsPublicIPAddress(%q) = %t, want %t", test.ip, got, test.want)
			}
		})
	}
}

func TestSafeSocketControl(t *testing.T) {
	tests := []struct {
		name    string
		network string
		address string
		wantErr bool
	}{
		{name: "public IPv4 TLS", network: "tcp4", address: "8.8.8.8:443"},
		{name: "public IPv6 HTTP", network: "tcp6", address: "[2606:4700:4700::1111]:80"},
		{name: "unsafe network", network: "udp4", address: "8.8.8.8:443", wantErr: true},
		{name: "invalid host port", network: "tcp4", address: "8.8.8.8", wantErr: true},
		{name: "hostname instead of IP", network: "tcp4", address: "example.com:443", wantErr: true},
		{name: "private address", network: "tcp4", address: "10.0.0.1:443", wantErr: true},
		{name: "unsafe port", network: "tcp4", address: "8.8.8.8:53", wantErr: true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			err := safeSocketControl(test.network, test.address)
			if (err != nil) != test.wantErr {
				t.Errorf("safeSocketControl(%q, %q) error = %v, wantErr %t", test.network, test.address, err, test.wantErr)
			}
		})
	}
}
