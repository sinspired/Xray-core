package conf

import (
	"encoding/json"
	"testing"

	tlsconfig "github.com/xtls/xray-core/transport/internet/tls"
)

func TestTLSConfigBuildAllowInsecure(t *testing.T) {
	tests := []struct {
		name string
		data string
		want bool
	}{
		{
			name: "enabled",
			data: `{"allowInsecure":true,"fingerprint":"chrome"}`,
			want: true,
		},
		{
			name: "disabled",
			data: `{"allowInsecure":false,"fingerprint":"chrome"}`,
			want: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var config TLSConfig
			if err := json.Unmarshal([]byte(tt.data), &config); err != nil {
				t.Fatalf("decode TLS config: %v", err)
			}

			message, err := config.Build()
			if err != nil {
				t.Fatalf("build TLS config: %v", err)
			}
			built, ok := message.(*tlsconfig.Config)
			if !ok {
				t.Fatalf("unexpected config type: %T", message)
			}
			if built.AllowInsecure != tt.want {
				t.Fatalf("AllowInsecure = %v, want %v", built.AllowInsecure, tt.want)
			}
		})
	}
}
