package cmd

import (
	"reflect"
	"testing"
)

func TestNormalizeCLIArgs(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want []string
	}{
		{
			name: "empty args",
			in:   nil,
			want: []string{},
		},
		{
			name: "legacy version and help flags",
			in:   []string{"-v"},
			want: []string{"--version"},
		},
		{
			name: "short help flag left for cobra",
			in:   []string{"-h"},
			want: []string{"-h"},
		},
		{
			name: "legacy single-dash long flags get double dash",
			in:   []string{"-webCert", "/etc/cert.pem", "-webCertKey", "/etc/key.pem"},
			want: []string{"--webCert", "/etc/cert.pem", "--webCertKey", "/etc/key.pem"},
		},
		{
			name: "legacy setting flags with show boolean value",
			in:   []string{"setting", "-show", "true", "-port", "2053"},
			want: []string{"setting", "--show=true", "--port", "2053"},
		},
		{
			name: "legacy setting flags with explicit reset",
			in:   []string{"setting", "-reset"},
			want: []string{"setting", "--reset"},
		},
		{
			name: "legacy remove_secret flag preserved without double dash mangling",
			in:   []string{"setting", "-remove_secret"},
			want: []string{"setting", "--remove_secret"},
		},
		{
			name: "migrate sqlite flag conversion",
			in:   []string{"migrate", "-sqlite-to-pg", "-sqlite", "/tmp/custom.db"},
			want: []string{"migrate", "--sqlite-to-pg", "--sqlite", "/tmp/custom.db"},
		},
		{
			name: "node subcommand flags stay intact",
			in:   []string{"node", "--port", "62051", "--env", "/etc/x-ui/x-ui-node-62051.env"},
			want: []string{"node", "--port", "62051", "--env", "/etc/x-ui/x-ui-node-62051.env"},
		},
		{
			name: "double dash flag before double-dash stop token preserved",
			in:   []string{"--", "-foo", "-v"},
			want: []string{"--", "-foo", "-v"},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got := NormalizeCLIArgs(tc.in)
			if !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("NormalizeCLIArgs(%v) = %v, want %v", tc.in, got, tc.want)
			}
		})
	}
}
