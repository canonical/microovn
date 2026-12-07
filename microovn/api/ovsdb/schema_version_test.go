package ovsdb

import (
	"net/url"
	"testing"
)

func TestMemberAddressMatches(t *testing.T) {
	tests := []struct {
		name    string
		url     string
		address string
		want    bool
	}{
		{
			name:    "IPv6 member",
			url:     "https://[fd2b:5d1a:7c93:101:0:1::]:6686",
			address: "[fd2b:5d1a:7c93:101:0:1::]:6686",
			want:    true,
		},
		{
			name:    "IPv4 member",
			url:     "https://192.0.2.10:6686",
			address: "192.0.2.10:6686",
			want:    true,
		},
		{
			name:    "hostname member",
			url:     "https://node-1:6686",
			address: "node-1:6686",
			want:    true,
		},
		{
			name:    "another member",
			url:     "https://[fd2b:5d1a:7c93:101:0:1::]:6686",
			address: "[fd2b:5d1a:7c93:101:0:1:0:1]:6686",
			want:    false,
		},
		{
			name:    "another port",
			url:     "https://[fd2b:5d1a:7c93:101:0:1::]:6686",
			address: "[fd2b:5d1a:7c93:101:0:1::]:7443",
			want:    false,
		},
		{
			name:    "no URL",
			url:     "",
			address: "[fd2b:5d1a:7c93:101:0:1::]:6686",
			want:    false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var clientURL *url.URL
			if tt.url != "" {
				clientURL, _ = url.Parse(tt.url)
			}

			if got := memberAddressMatches(clientURL, tt.address); got != tt.want {
				t.Errorf("memberAddressMatches(%q, %q) = %v, want %v", tt.url, tt.address, got, tt.want)
			}
		})
	}
}
