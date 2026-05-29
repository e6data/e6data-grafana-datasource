package models

import (
	"testing"

	"github.com/grafana/grafana-plugin-sdk-go/backend"
)

func loadFrom(t *testing.T, jsonData string, secure map[string]string) (*Settings, error) {
	t.Helper()
	return LoadSettings(backend.DataSourceInstanceSettings{
		JSONData:                []byte(jsonData),
		DecryptedSecureJSONData: secure,
	})
}

func TestLoadSettingsAppliesDefaults(t *testing.T) {
	s, err := loadFrom(t,
		`{"host":"engine.e6data.com","username":"u@e6data.com"}`,
		map[string]string{"accessToken": "tok-123456"},
	)
	if err != nil {
		t.Fatal(err)
	}
	if s.Port != DefaultPort {
		t.Fatalf("expected default port %d, got %d", DefaultPort, s.Port)
	}
	if s.QueryTimeout().Seconds() != DefaultQueryTimeout.Seconds() {
		t.Fatalf("unexpected query timeout %v", s.QueryTimeout())
	}
	if s.MaxRows != DefaultMaxRows {
		t.Fatalf("unexpected max rows %d", s.MaxRows)
	}
	if s.AccessToken != "tok-123456" {
		t.Fatal("access token not loaded from secure data")
	}
}

func TestLoadSettingsValidation(t *testing.T) {
	tests := []struct {
		name    string
		json    string
		secure  map[string]string
		wantErr bool
	}{
		{"missing host", `{"username":"u"}`, map[string]string{"accessToken": "tok-123456"}, true},
		{"missing token", `{"host":"h","username":"u"}`, nil, true},
		{"missing username", `{"host":"h"}`, map[string]string{"accessToken": "tok-123456"}, true},
		{"bad port", `{"host":"h","username":"u","port":70000}`, map[string]string{"accessToken": "tok-123456"}, true},
		{"host with space", `{"host":"a b","username":"u"}`, map[string]string{"accessToken": "tok-123456"}, true},
		{"control char in catalog", "{\"host\":\"h\",\"username\":\"u\",\"catalog\":\"a\\u0001b\"}", map[string]string{"accessToken": "tok-123456"}, true},
		{"bad ca cert", `{"host":"h","username":"u"}`, map[string]string{"accessToken": "tok-123456", "caCert": "garbage"}, true},
		{"valid", `{"host":"engine.e6data.com","username":"u@e6data.com","catalog":"hive","database":"db","clusterName":"abc"}`, map[string]string{"accessToken": "tok-123456"}, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := loadFrom(t, tt.json, tt.secure)
			if (err != nil) != tt.wantErr {
				t.Fatalf("err=%v wantErr=%v", err, tt.wantErr)
			}
		})
	}
}

func TestSettingsNeverSerializesSecrets(t *testing.T) {
	s := &Settings{Host: "h", AccessToken: "tok-secret", CACert: "ca"}
	// The json:"-" tags ensure secrets cannot leak via marshaling of Settings.
	b, err := marshalForTest(s)
	if err != nil {
		t.Fatal(err)
	}
	if contains(b, "tok-secret") || contains(b, `"ca"`) {
		t.Fatalf("secrets leaked in serialized settings: %s", b)
	}
}
