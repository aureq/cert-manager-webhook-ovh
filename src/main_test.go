package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/cert-manager/cert-manager/pkg/acme/webhook/apis/acme/v1alpha1"
	"github.com/ovh/go-ovh/ovh"

	// acmetest "github.com/cert-manager/cert-manager/test/acme"
	corev1 "k8s.io/api/core/v1"
	extapi "k8s.io/apiextensions-apiserver/pkg/apis/apiextensions/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/client-go/kubernetes/fake"
)

// jsonRaw wraps a JSON string into an *extapi.JSON suitable for loadConfig().
func jsonRaw(s string) *extapi.JSON {
	return &extapi.JSON{Raw: []byte(s)}
}

// makeSecret creates a Kubernetes Secret object for use with the fake clientset.
func makeSecret(namespace, name string, data map[string][]byte) *corev1.Secret {
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: namespace,
		},
		Data: data,
	}
}

// solverWithSecrets creates an ovhDNSProviderSolver with a fake Kubernetes
// clientset pre-loaded with the given secrets.
func solverWithSecrets(secrets ...*corev1.Secret) *ovhDNSProviderSolver {
	objs := make([]runtime.Object, len(secrets))
	for i, s := range secrets {
		objs[i] = s
	}
	return &ovhDNSProviderSolver{
		client: fake.NewClientset(objs...),
	}
}

func TestValidateProviderConfig(t *testing.T) {
	s := &ovhDNSProviderSolver{}

	// fixture := acmetest.NewFixture(&ovhDNSProviderSolver{},
	// 	acmetest.SetResolvedZone(zone),
	// 	acmetest.SetAllowAmbientCredentials(false),
	// 	acmetest.SetManifestPath("testdata/ovh"),
	// )

	//need to uncomment and  RunConformance delete runBasic and runExtended once https://github.com/cert-manager/cert-manager/pull/4835 is merged
	// fixture.RunConformance(t)
	// fixture.RunBasic(t)
	// fixture.RunExtended(t)

	// No endpoint provided
	err := s.validateProviderConfig(&ovhDNSProviderConfig{}, false)
	if err == nil || err.Error() != "no endpoint provided in OVH config" {
		t.Errorf("expected missing endpoint error, got %v", err)
	}

	// No application key
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "application",
	}, false)
	if err == nil || err.Error() != "no application key provided in OVH config" {
		t.Errorf("expected application key error, got %v", err)
	}

	// No application secret
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "application",
		ApplicationKeyRef:    corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationKey"}},
	}, false)
	if err == nil || err.Error() != "no application secret provided in OVH config" {
		t.Errorf("expected application secret error, got %v", err)
	}

	// No consumer key nor application consumer key
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "application",
		ApplicationKeyRef:    corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationKey"}},
		ApplicationSecretRef: corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationSecret"}},
	}, false)
	if err == nil || err.Error() != "no application consumer key provided in OVH config" {
		t.Errorf("expected consumer key error, got %v", err)
	}

	// No OAuth2 Client ID
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "oauth2",
	}, false)
	if err == nil || err.Error() != "no oauth2 client ID provided in OVH config" {
		t.Errorf("expected oauth2 clientID error, got %v", err)
	}

	// No OAuth2 Client Secret
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "oauth2",
		Oauth2ClientIDRef:    corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "oauth2ClientId"}},
	}, false)
	if err == nil || err.Error() != "no oauth2 client secret provided in OVH config" {
		t.Errorf("expected oauth2 client secret error, got %v", err)
	}

	// Invalid Authentication Method
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "foo",
	}, false)
	if err == nil || err.Error() != "invalid value for authentication method, allowed values: 'application' and 'oauth2'" {
		t.Errorf("expected invalid method error, got %v", err)
	}

	// Valid configuration for Application
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:                  "ovh-eu",
		AuthenticationMethod:      "application",
		ApplicationKeyRef:         corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationKey"}},
		ApplicationSecretRef:      corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationSecret"}},
		ApplicationConsumerKeyRef: corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationCustomerKey"}},
	}, false)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}

	// Valid configuration for OAuth2
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:              "ovh-eu",
		AuthenticationMethod:  "oauth2",
		Oauth2ClientIDRef:     corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "oauth2ClientId"}},
		Oauth2ClientSecretRef: corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "oauth2ClientSecret"}},
	}, false)
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

// TestName verifies that the solver returns the correct name identifier.
// A wrong name would silently prevent cert-manager from routing DNS challenges
// to this solver.
func TestName(t *testing.T) {
	s := &ovhDNSProviderSolver{}
	if name := s.Name(); name != "ovh" {
		t.Errorf("expected solver name 'ovh', got %q", name)
	}
}

// TestLoadConfig verifies JSON configuration parsing, covering nil input,
// valid configs, malformed JSON, type mismatches, unknown fields, and large
// payloads to ensure stability and security against malformed input.
func TestLoadConfig(t *testing.T) {
	tests := []struct {
		name    string
		input   *extapi.JSON
		wantErr bool
		errMsg  string
		check   func(t *testing.T, cfg ovhDNSProviderConfig)
	}{
		{
			// Stability: loadConfig must handle nil input without panicking.
			name:    "nil input returns empty config",
			input:   nil,
			wantErr: false,
			check: func(t *testing.T, cfg ovhDNSProviderConfig) {
				if cfg.Endpoint != "" {
					t.Errorf("expected empty endpoint, got %q", cfg.Endpoint)
				}
			},
		},
		{
			// Stability: an empty JSON object should produce a zero-value config.
			name:    "empty JSON object",
			input:   jsonRaw(`{}`),
			wantErr: false,
			check: func(t *testing.T, cfg ovhDNSProviderConfig) {
				if cfg.Endpoint != "" || cfg.AuthenticationMethod != "" {
					t.Error("expected zero-value config for empty JSON object")
				}
				// A missing resolutionMethod stays empty, and the webhook reads it as dnsOnly.
				if cfg.ResolutionMethod != "" {
					t.Errorf("expected empty resolutionMethod, got %q", cfg.ResolutionMethod)
				}
			},
		},
		{
			// Stability: all fields should be correctly populated from valid JSON.
			name: "valid full config with all fields",
			input: jsonRaw(`{
				"endpoint": "ovh-eu",
				"authenticationMethod": "application",
				"resolutionMethod": "apiThenDns",
				"applicationKeyRef": {"name": "secret1", "key": "appKey"},
				"applicationSecretRef": {"name": "secret1", "key": "appSecret"},
				"applicationConsumerKeyRef": {"name": "secret1", "key": "consumerKey"},
				"oauth2ClientIDRef": {"name": "secret2", "key": "clientId"},
				"oauth2ClientSecretRef": {"name": "secret2", "key": "clientSecret"}
			}`),
			wantErr: false,
			check: func(t *testing.T, cfg ovhDNSProviderConfig) {
				if cfg.Endpoint != "ovh-eu" {
					t.Errorf("expected endpoint 'ovh-eu', got %q", cfg.Endpoint)
				}
				if cfg.AuthenticationMethod != "application" {
					t.Errorf("expected authMethod 'application', got %q", cfg.AuthenticationMethod)
				}
				if cfg.ResolutionMethod != "apiThenDns" {
					t.Errorf("expected resolutionMethod 'apiThenDns', got %q", cfg.ResolutionMethod)
				}
				if cfg.ApplicationKeyRef.Name != "secret1" || cfg.ApplicationKeyRef.Key != "appKey" {
					t.Errorf("unexpected ApplicationKeyRef: %+v", cfg.ApplicationKeyRef)
				}
				if cfg.ApplicationSecretRef.Name != "secret1" || cfg.ApplicationSecretRef.Key != "appSecret" {
					t.Errorf("unexpected ApplicationSecretRef: %+v", cfg.ApplicationSecretRef)
				}
				if cfg.ApplicationConsumerKeyRef.Name != "secret1" || cfg.ApplicationConsumerKeyRef.Key != "consumerKey" {
					t.Errorf("unexpected ApplicationConsumerKeyRef: %+v", cfg.ApplicationConsumerKeyRef)
				}
				if cfg.Oauth2ClientIDRef.Name != "secret2" || cfg.Oauth2ClientIDRef.Key != "clientId" {
					t.Errorf("unexpected Oauth2ClientIDRef: %+v", cfg.Oauth2ClientIDRef)
				}
				if cfg.Oauth2ClientSecretRef.Name != "secret2" || cfg.Oauth2ClientSecretRef.Key != "clientSecret" {
					t.Errorf("unexpected Oauth2ClientSecretRef: %+v", cfg.Oauth2ClientSecretRef)
				}
			},
		},
		{
			// Stability: partial config should populate only provided fields.
			name:    "partial config with only endpoint",
			input:   jsonRaw(`{"endpoint": "ovh-ca"}`),
			wantErr: false,
			check: func(t *testing.T, cfg ovhDNSProviderConfig) {
				if cfg.Endpoint != "ovh-ca" {
					t.Errorf("expected endpoint 'ovh-ca', got %q", cfg.Endpoint)
				}
				if cfg.AuthenticationMethod != "" {
					t.Errorf("expected empty authMethod, got %q", cfg.AuthenticationMethod)
				}
			},
		},
		{
			// Security: syntactically invalid JSON must be rejected to prevent
			// misconfiguration from silently passing through.
			name:    "invalid JSON syntax",
			input:   jsonRaw(`{invalid`),
			wantErr: true,
			errMsg:  "error decoding OVH config",
		},
		{
			// Security: unknown fields in user-supplied config must be silently
			// ignored and not populate unexpected struct fields.
			name:    "unknown fields are ignored",
			input:   jsonRaw(`{"endpoint": "ovh-eu", "maliciousField": "evil"}`),
			wantErr: false,
			check: func(t *testing.T, cfg ovhDNSProviderConfig) {
				if cfg.Endpoint != "ovh-eu" {
					t.Errorf("expected endpoint 'ovh-eu', got %q", cfg.Endpoint)
				}
			},
		},
		{
			// Security: a type mismatch (number instead of string) must produce
			// an error rather than silently coercing the value.
			name:    "wrong type for string field",
			input:   jsonRaw(`{"endpoint": 12345}`),
			wantErr: true,
			errMsg:  "error decoding OVH config",
		},
		{
			// Stability: nested SecretKeySelector structs must deserialize correctly.
			name:    "nested SecretKeySelector",
			input:   jsonRaw(`{"applicationKeyRef": {"name": "my-secret", "key": "my-key"}}`),
			wantErr: false,
			check: func(t *testing.T, cfg ovhDNSProviderConfig) {
				if cfg.ApplicationKeyRef.Name != "my-secret" {
					t.Errorf("expected ref name 'my-secret', got %q", cfg.ApplicationKeyRef.Name)
				}
				if cfg.ApplicationKeyRef.Key != "my-key" {
					t.Errorf("expected ref key 'my-key', got %q", cfg.ApplicationKeyRef.Key)
				}
			},
		},
		{
			// Stability: empty raw bytes are not valid JSON and must error.
			name:    "empty raw bytes",
			input:   &extapi.JSON{Raw: []byte{}},
			wantErr: true,
			errMsg:  "error decoding OVH config",
		},
		{
			// Security: a very large JSON payload must not cause a panic (DoS resilience).
			name:    "large payload does not panic",
			input:   jsonRaw(`{"endpoint": "` + strings.Repeat("a", 1024*1024) + `"}`),
			wantErr: false,
			check: func(t *testing.T, cfg ovhDNSProviderConfig) {
				if len(cfg.Endpoint) != 1024*1024 {
					t.Errorf("expected 1MB endpoint string, got length %d", len(cfg.Endpoint))
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg, err := loadConfig(tt.input)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.check != nil {
				tt.check(t, cfg)
			}
		})
	}
}

// TestGetSubDomain verifies subdomain extraction from FQDNs, including
// trailing dots, empty inputs, partial suffix matches, and deeply nested
// subdomains. Incorrect extraction could cause DNS records to be created
// or deleted on the wrong subdomain, which is both a stability and security concern.
func TestGetSubDomain(t *testing.T) {
	tests := []struct {
		name     string
		domain   string
		fqdn     string
		expected string
	}{
		// Stability: standard ACME challenge subdomain extraction.
		{"standard ACME challenge", "example.com", "_acme-challenge.example.com", "_acme-challenge"},
		// Stability: multi-level subdomain must preserve all levels.
		{"nested subdomain", "example.com", "_acme-challenge.sub.example.com", "_acme-challenge.sub"},
		// Stability: cert-manager may send FQDNs with trailing dots.
		{"FQDN with trailing dot", "example.com", "_acme-challenge.example.com.", "_acme-challenge"},
		// Stability: domain with trailing dot must be normalized.
		{"domain with trailing dot", "example.com.", "_acme-challenge.example.com", "_acme-challenge"},
		// Stability: both domain and FQDN with trailing dots.
		{"both with trailing dots", "example.com.", "_acme-challenge.example.com.", "_acme-challenge"},
		// Stability: apex domain (FQDN equals domain) returns empty string.
		{"FQDN equals domain", "example.com", "example.com", ""},
		// Stability: both with dots and equal.
		{"FQDN equals domain both dotted", "example.com.", "example.com.", ""},
		// Security: when domain is not found in FQDN, returns full FQDN without panic.
		{"domain not in FQDN", "other.com", "_acme-challenge.example.com", "_acme-challenge.example.com"},
		// Security: empty domain must not panic.
		{"empty domain", "", "_acme-challenge.example.com", "_acme-challenge.example.com"},
		// Security: empty FQDN must not panic.
		{"empty fqdn", "example.com", "", ""},
		// Security: both empty must not panic.
		{"both empty", "", "", ""},
		// Security: partial suffix match must NOT match. "le.com" is a suffix of
		// "example.com" but not at a dot boundary. This prevents acting on wrong domains.
		{"partial suffix match at non-boundary", "le.com", "_acme-challenge.example.com", "_acme-challenge.example.com"},
		// Stability: deeply nested subdomains must be fully preserved.
		{"deeply nested subdomain", "example.com", "a.b.c.d.e.example.com", "a.b.c.d.e"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := getSubDomain(tt.domain, tt.fqdn)
			if result != tt.expected {
				t.Errorf("getSubDomain(%q, %q) = %q, want %q", tt.domain, tt.fqdn, result, tt.expected)
			}
		})
	}
}

// TestValidateAmbientCredentials verifies that when allowAmbientCredentials
// is true, all config validation is bypassed. This is security-relevant because
// it documents an intentional bypass -- OVH client will load credentials from
// environment variables and ovh.conf files instead of Kubernetes secrets.
func TestValidateAmbientCredentials(t *testing.T) {
	s := &ovhDNSProviderSolver{}

	// Security: completely empty config with ambient=true must pass validation,
	// since credentials will come from the environment.
	err := s.validateProviderConfig(&ovhDNSProviderConfig{}, true)
	if err != nil {
		t.Errorf("expected no error with ambient credentials and empty config, got %v", err)
	}

	// Security: even an invalid auth method with ambient=true must pass,
	// confirming ambient mode skips all checks.
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "invalid-method",
	}, true)
	if err != nil {
		t.Errorf("expected no error with ambient credentials and invalid auth method, got %v", err)
	}
}

// TestValidateEdgeCases covers authentication method edge cases to ensure
// no bypass via case variation, whitespace, or missing values.
func TestValidateEdgeCases(t *testing.T) {
	s := &ovhDNSProviderSolver{}

	// Security: empty authentication method must be rejected (falls into default case).
	err := s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "",
	}, false)
	if err == nil {
		t.Error("expected error for empty authentication method, got nil")
	}

	// Security: uppercase "Application" must be rejected. The auth method check
	// is case-sensitive, preventing bypass via case variation.
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "Application",
	}, false)
	if err == nil {
		t.Error("expected error for uppercase 'Application', got nil")
	}

	// Security: whitespace-padded auth method must be rejected. No trimming
	// means " application " is not the same as "application".
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: " application ",
	}, false)
	if err == nil {
		t.Error("expected error for whitespace-padded auth method, got nil")
	}

	// Security: ApplicationKeyRef with Key set but Name empty must be rejected.
	// Having only a Key without a secret Name is insufficient to retrieve credentials.
	err = s.validateProviderConfig(&ovhDNSProviderConfig{
		Endpoint:             "ovh-eu",
		AuthenticationMethod: "application",
		ApplicationKeyRef:    corev1.SecretKeySelector{Key: "some-key"},
	}, false)
	if err == nil {
		t.Error("expected error when ApplicationKeyRef has Key but no Name")
	}
}

// TestSecret verifies Kubernetes secret retrieval, including value sanitization
// (trailing newline trimming), error handling for missing secrets/keys,
// and namespace isolation to prevent cross-namespace secret access.
func TestSecret(t *testing.T) {
	tests := []struct {
		name      string
		secrets   []*corev1.Secret
		ref       corev1.SecretKeySelector
		namespace string
		wantVal   string
		wantErr   bool
		errMsg    string
	}{
		{
			// Stability: basic secret retrieval must work correctly.
			name: "happy path retrieves correct value",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{"token": []byte("abc123")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantVal:   "abc123",
		},
		{
			// Security: credentials often have trailing newlines from file-based
			// secret creation. TrimSuffix ensures they are removed.
			name: "trailing newline is trimmed",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{"token": []byte("abc123\n")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantVal:   "abc123",
		},
		{
			// Stability: values without trailing newlines must not be altered.
			name: "no trailing newline unchanged",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{"token": []byte("abc123")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantVal:   "abc123",
		},
		{
			// Security: a secret containing only a newline should produce an empty
			// string after trimming, not a newline character.
			name: "value with only newline",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{"token": []byte("\n")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantVal:   "",
		},
		{
			// Security: TrimSuffix only removes one trailing "\n". Multiple trailing
			// newlines should leave all but the last.
			name: "multiple trailing newlines trims only last",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{"token": []byte("abc\n\n")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantVal:   "abc\n",
		},
		{
			// Security: embedded newlines within a value must be preserved.
			name: "embedded newline preserved",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{"token": []byte("abc\ndef")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantVal:   "abc\ndef",
		},
		{
			// Security: empty ref.Name must be rejected early without making any
			// Kubernetes API call.
			name:      "empty ref name returns error",
			secrets:   nil,
			ref:       corev1.SecretKeySelector{Key: "token"},
			namespace: "default",
			wantErr:   true,
			errMsg:    "no secret name specified",
		},
		{
			// Stability: requesting a non-existent secret must return an error.
			name:      "secret not found",
			secrets:   nil,
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "nonexistent"}, Key: "token"},
			namespace: "default",
			wantErr:   true,
		},
		{
			// Stability: requesting a key that does not exist in the secret data
			// must return a descriptive error.
			name: "key not found in secret",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{"token": []byte("abc")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "wrong-key"},
			namespace: "default",
			wantErr:   true,
			errMsg:    "key not found",
		},
		{
			// Security: a secret in namespace "other" must not be accessible from
			// namespace "default". This verifies namespace isolation.
			name: "wrong namespace enforces isolation",
			secrets: []*corev1.Secret{
				makeSecret("other", "my-secret", map[string][]byte{"token": []byte("abc")}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantErr:   true,
		},
		{
			// Stability: a secret with an empty Data map must return a key-not-found error.
			name: "empty data map",
			secrets: []*corev1.Secret{
				makeSecret("default", "my-secret", map[string][]byte{}),
			},
			ref:       corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "my-secret"}, Key: "token"},
			namespace: "default",
			wantErr:   true,
			errMsg:    "key not found",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := solverWithSecrets(tt.secrets...)
			val, err := s.secret(tt.ref, tt.namespace)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("expected error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if val != tt.wantVal {
				t.Errorf("expected value %q, got %q", tt.wantVal, val)
			}
		})
	}
}

// TestConfigJSONFieldNames verifies that JSON serialization field names match
// the expected camelCase names, and that a roundtrip marshal/unmarshal produces
// an identical config. This prevents silent misconfiguration if JSON tags are
// accidentally changed.
func TestConfigJSONFieldNames(t *testing.T) {
	// Stability: roundtrip marshal/unmarshal must produce identical config.
	t.Run("roundtrip marshal unmarshal", func(t *testing.T) {
		original := ovhDNSProviderConfig{
			Endpoint:                  "ovh-eu",
			AuthenticationMethod:      "application",
			ResolutionMethod:          "dnsOnly",
			ApplicationKeyRef:         corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "s1"}, Key: "k1"},
			ApplicationSecretRef:      corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "s2"}, Key: "k2"},
			ApplicationConsumerKeyRef: corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "s3"}, Key: "k3"},
			Oauth2ClientIDRef:         corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "s4"}, Key: "k4"},
			Oauth2ClientSecretRef:     corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "s5"}, Key: "k5"},
		}

		data, err := json.Marshal(original)
		if err != nil {
			t.Fatalf("failed to marshal config: %v", err)
		}

		var restored ovhDNSProviderConfig
		if err := json.Unmarshal(data, &restored); err != nil {
			t.Fatalf("failed to unmarshal config: %v", err)
		}

		if original != restored {
			t.Errorf("roundtrip mismatch:\n  original: %+v\n  restored: %+v", original, restored)
		}
	})

	// Security: verify expected JSON field names appear in marshaled output.
	// Incorrect tags would cause user-supplied config to silently fail to populate.
	t.Run("expected JSON field names present", func(t *testing.T) {
		cfg := ovhDNSProviderConfig{
			Endpoint:             "ovh-eu",
			AuthenticationMethod: "application",
			ResolutionMethod:     "apiThenDns",
			ApplicationKeyRef:    corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "s1"}},
		}

		data, err := json.Marshal(cfg)
		if err != nil {
			t.Fatalf("failed to marshal: %v", err)
		}
		jsonStr := string(data)

		expectedFields := []string{
			`"endpoint"`,
			`"authenticationMethod"`,
			`"resolutionMethod"`,
			`"applicationKeyRef"`,
			`"applicationSecretRef"`,
			`"applicationConsumerKeyRef"`,
			`"oauth2ClientIDRef"`,
			`"oauth2ClientSecretRef"`,
		}
		for _, field := range expectedFields {
			if !strings.Contains(jsonStr, field) {
				t.Errorf("expected JSON field %s not found in output: %s", field, jsonStr)
			}
		}
	})

	// Security: snake_case field names must NOT populate the struct. This ensures
	// only the correct camelCase JSON tags are accepted.
	t.Run("snake_case field names rejected", func(t *testing.T) {
		input := `{"authentication_method": "application", "endpoint": "ovh-eu"}`
		var cfg ovhDNSProviderConfig
		if err := json.Unmarshal([]byte(input), &cfg); err != nil {
			t.Fatalf("unexpected unmarshal error: %v", err)
		}
		if cfg.AuthenticationMethod != "" {
			t.Errorf("snake_case 'authentication_method' should not populate AuthenticationMethod, got %q", cfg.AuthenticationMethod)
		}
		// The camelCase endpoint should still work.
		if cfg.Endpoint != "ovh-eu" {
			t.Errorf("expected endpoint 'ovh-eu', got %q", cfg.Endpoint)
		}
	})
}

// `TestParseResolverAPIErrorDelay` verifies how the webhook reads
// RESOLVER_API_ERROR_DELAY. An empty value gives the default of 10 seconds. A
// number without a unit is expressed in seconds. Values less than 1 second and
// invalid values are rejected.
func TestParseResolverAPIErrorDelay(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    time.Duration
		wantErr bool
	}{
		{name: "empty value gives the default", value: "", want: 10 * time.Second},
		{name: "number without unit is seconds", value: "10", want: 10 * time.Second},
		{name: "minimum without unit", value: "1", want: time.Second},
		{name: "decimal number without unit is seconds", value: "1.5", want: 1500 * time.Millisecond},
		{name: "seconds", value: "30s", want: 30 * time.Second},
		{name: "minimum with unit", value: "1s", want: time.Second},
		{name: "minimum in milliseconds", value: "1000ms", want: time.Second},
		{name: "minutes", value: "2m", want: 2 * time.Minute},
		{name: "hours", value: "1h", want: time.Hour},
		{name: "combined units", value: "1m30s", want: 90 * time.Second},
		{name: "large value without unit has no maximum", value: "86400", want: 24 * time.Hour},
		{name: "zero is less than the minimum", value: "0", wantErr: true},
		{name: "zero seconds is less than the minimum", value: "0s", wantErr: true},
		{name: "decimal less than the minimum", value: "0.5", wantErr: true},
		{name: "milliseconds less than the minimum", value: "999ms", wantErr: true},
		{name: "negative number", value: "-5", wantErr: true},
		{name: "negative duration", value: "-5s", wantErr: true},
		{name: "unknown unit", value: "10x", wantErr: true},
		{name: "unit without number", value: "s", wantErr: true},
		{name: "text", value: "ten seconds", wantErr: true},
		{name: "surrounding spaces", value: " 10s ", wantErr: true},
		{name: "space between units is not a Go duration", value: "1m 30s", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseResolverAPIErrorDelay(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got delay %s", tt.value, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.value, err)
			}
			if got != tt.want {
				t.Errorf("parseResolverAPIErrorDelay(%q) = %s, want %s", tt.value, got, tt.want)
			}
		})
	}
}

// `fakeOVHServer` is a stub of the OVH API. It answers the calls the webhook
// makes for any DNS zone, and it records each route it served. A test reads the
// routes back to know which DNS zone the webhook acted on.
type fakeOVHServer struct {
	*httptest.Server
	mu     sync.Mutex
	routes []string
}

// record adds a served route to the list.
func (f *fakeOVHServer) record(route string) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.routes = append(f.routes, route)
}

// routeWasCalled reports whether the stub served the given route, for example
// "GET /domain/zone/example.com/status".
func (f *fakeOVHServer) routeWasCalled(route string) bool {
	f.mu.Lock()
	defer f.mu.Unlock()
	for _, served := range f.routes {
		if served == route {
			return true
		}
	}
	return false
}

// `zoneAPIRoute` strips the DNS zone from an OVH API path, so the stub answers
// every zone the same way. "GET" and "/domain/zone/example.com/status" give
// "GET /status". The second result is false when the path is not below a zone.
func zoneAPIRoute(method, path string) (string, bool) {
	const prefix = "/domain/zone/"
	if !strings.HasPrefix(path, prefix) {
		return "", false
	}
	rest := strings.TrimPrefix(path, prefix)
	slash := strings.Index(rest, "/")
	if slash < 0 {
		return "", false
	}
	return method + " " + rest[slash:], true
}

// `fakeOVHOptions` configures the OVH API stub.
type fakeOVHOptions struct {
	// failAll answers HTTP 403 to every authenticated call, like an invalid credential.
	failAll bool
	// failZoneList answers HTTP 403 to GET /domain/zone only, like a credential
	// without the right to read the zone list.
	failZoneList bool
	// zones is the zone list the stub answers, example.com when empty.
	zones []string
}

// `fakeOVHAPI` starts an HTTP server that acts as the OVH API. GET /domain/zone
// answers the zone list of the options. The stub serves every DNS zone the same
// way, and records the routes it served.
func fakeOVHAPI(t *testing.T, opts fakeOVHOptions) *fakeOVHServer {
	t.Helper()
	zones := opts.zones
	if len(zones) == 0 {
		zones = []string{"example.com"}
	}
	zoneList, err := json.Marshal(zones)
	if err != nil {
		t.Fatalf("failed to encode the zone list: %v", err)
	}

	f := &fakeOVHServer{}
	f.Server = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		route := r.Method + " " + r.URL.Path
		f.record(route)

		switch {
		case route == "GET /auth/time":
			fmt.Fprint(w, time.Now().Unix())
			return
		case opts.failAll || (route == "GET /domain/zone" && opts.failZoneList):
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"errorCode":"INVALID_CREDENTIAL","httpCode":"403 Forbidden","message":"This credential is not valid"}`)
			return
		case route == "GET /domain/zone":
			fmt.Fprint(w, string(zoneList))
			return
		}

		zoneRoute, ok := zoneAPIRoute(r.Method, r.URL.Path)
		if !ok {
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"message":"unexpected call %s"}`, route)
			return
		}

		switch zoneRoute {
		case "GET /status":
			fmt.Fprint(w, `{"isDeployed":true}`)
		case "POST /record":
			fmt.Fprint(w, `{"id":1,"fieldType":"TXT","subDomain":"_acme-challenge","target":"challenge-key","ttl":60}`)
		case "GET /record":
			fmt.Fprint(w, `[1]`)
		case "GET /record/1":
			fmt.Fprint(w, `{"id":1,"fieldType":"TXT","subDomain":"_acme-challenge","target":"\"challenge-key\"","ttl":60}`)
		case "DELETE /record/1", "POST /refresh":
			fmt.Fprint(w, `null`)
		default:
			w.WriteHeader(http.StatusNotFound)
			fmt.Fprintf(w, `{"message":"unexpected call %s"}`, route)
		}
	}))
	t.Cleanup(f.Close)
	return f
}

// `TestResolverAPIErrorDelay` verifies that Present() and CleanUp() wait for the
// configured delay before they return an OVH API error. The delay slows down
// the retries from cert-manager when the OVH credentials are invalid. When the
// OVH API calls succeed, both functions must return without the delay.
func TestResolverAPIErrorDelay(t *testing.T) {
	const delay = time.Second

	tests := []struct {
		name     string
		call     func(*ovhDNSProviderSolver, *v1alpha1.ChallengeRequest) error
		apiFails bool
	}{
		{name: "Present waits after an OVH API error", call: (*ovhDNSProviderSolver).Present, apiFails: true},
		{name: "CleanUp waits after an OVH API error", call: (*ovhDNSProviderSolver).CleanUp, apiFails: true},
		{name: "Present returns at once on success", call: (*ovhDNSProviderSolver).Present, apiFails: false},
		{name: "CleanUp returns at once on success", call: (*ovhDNSProviderSolver).CleanUp, apiFails: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := fakeOVHAPI(t, fakeOVHOptions{failAll: tt.apiFails})
			s := solverWithSecrets(makeSecret("default", "ovh-credentials", map[string][]byte{
				"applicationKey":         []byte("app-key"),
				"applicationSecret":      []byte("app-secret"),
				"applicationConsumerKey": []byte("consumer-key"),
			}))
			s.resolverAPIErrorDelay = delay

			ch := &v1alpha1.ChallengeRequest{
				ResourceNamespace: "default",
				ResolvedZone:      "example.com.",
				ResolvedFQDN:      "_acme-challenge.example.com.",
				Key:               "challenge-key",
				Config: jsonRaw(fmt.Sprintf(`{
					"endpoint": %q,
					"authenticationMethod": "application",
					"applicationKeyRef": {"name": "ovh-credentials", "key": "applicationKey"},
					"applicationSecretRef": {"name": "ovh-credentials", "key": "applicationSecret"},
					"applicationConsumerKeyRef": {"name": "ovh-credentials", "key": "applicationConsumerKey"}
				}`, server.URL)),
			}

			start := time.Now()
			err := tt.call(s, ch)
			elapsed := time.Since(start)

			if tt.apiFails {
				if err == nil {
					t.Fatal("expected an OVH API error, got nil")
				}
				if !strings.Contains(err.Error(), "This credential is not valid") {
					t.Errorf("expected the OVH API error to be returned unchanged, got %q", err.Error())
				}
				if elapsed < delay {
					t.Errorf("expected the error after at least %s, got it after %s", delay, elapsed)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if elapsed >= delay {
				t.Errorf("expected no delay on success, took %s", elapsed)
			}
		})
	}
}

// `solverWithOVHSecrets` creates a solver with the OVH application credentials
// used by the tests. The secret sits in the namespace of the challenge.
func solverWithOVHSecrets() *ovhDNSProviderSolver {
	return solverWithSecrets(makeSecret("default", "ovh-credentials", map[string][]byte{
		"applicationKey":         []byte("app-key"),
		"applicationSecret":      []byte("app-secret"),
		"applicationConsumerKey": []byte("consumer-key"),
	}))
}

// `challengeFor` builds a challenge request, and the issuer config that goes
// with it. An empty resolutionMethod leaves the field out of the config, like an
// issuer written before this option existed.
func challengeFor(t *testing.T, endpoint, resolutionMethod, dnsName, resolvedFQDN, resolvedZone string) *v1alpha1.ChallengeRequest {
	t.Helper()

	config := map[string]any{
		"endpoint":                  endpoint,
		"authenticationMethod":      "application",
		"applicationKeyRef":         map[string]string{"name": "ovh-credentials", "key": "applicationKey"},
		"applicationSecretRef":      map[string]string{"name": "ovh-credentials", "key": "applicationSecret"},
		"applicationConsumerKeyRef": map[string]string{"name": "ovh-credentials", "key": "applicationConsumerKey"},
	}
	if resolutionMethod != "" {
		config["resolutionMethod"] = resolutionMethod
	}
	raw, err := json.Marshal(config)
	if err != nil {
		t.Fatalf("failed to encode the issuer config: %v", err)
	}

	return &v1alpha1.ChallengeRequest{
		ResourceNamespace: "default",
		DNSName:           dnsName,
		ResolvedFQDN:      resolvedFQDN,
		ResolvedZone:      resolvedZone,
		Key:               "challenge-key",
		Config:            jsonRaw(string(raw)),
	}
}

// `TestParseResolutionMethod` checks the `resolutionMethod` values the webhook
// accepts. An empty value gives `dnsOnly`, the behaviour of releases without this
// option. The comparison is case sensitive, and a space or a wrong spelling is
// an error, so a typo cannot silently change how the DNS zone is resolved.
func TestParseResolutionMethod(t *testing.T) {
	tests := []struct {
		name    string
		value   string
		want    ResolutionMethod
		wantErr bool
	}{
		// Stability: an issuer config without `resolutionMethod` keeps the historic behaviour.
		{name: "empty value gives the default", value: "", want: resolutionMethodDNSOnly},
		{name: "dnsOnly", value: "dnsOnly", want: resolutionMethodDNSOnly},
		{name: "apiOnly", value: "apiOnly", want: resolutionMethodAPIOnly},
		{name: "apiThenDns", value: "apiThenDns", want: resolutionMethodAPIThenDNS},
		// Security: only the three documented values are accepted.
		{name: "unknown value", value: "foo", wantErr: true},
		{name: "uppercase is rejected", value: "APIONLY", wantErr: true},
		{name: "other capitalisation is rejected", value: "apithendns", wantErr: true},
		{name: "short form is rejected", value: "api", wantErr: true},
		{name: "dns short form is rejected", value: "dns", wantErr: true},
		{name: "kebab case is rejected", value: "api-then-dns", wantErr: true},
		{name: "surrounding spaces are rejected", value: " apiOnly ", wantErr: true},
		{name: "null string is rejected", value: "null", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseResolutionMethod(tt.value)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error for %q, got %q", tt.value, got)
				}
				if !strings.Contains(err.Error(), "invalid value for resolution method") {
					t.Errorf("expected a resolution method error, got %q", err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.value, err)
			}
			if got != tt.want {
				t.Errorf("parseResolutionMethod(%q) = %q, want %q", tt.value, got, tt.want)
			}
		})
	}
}

// TestValidateProviderConfigResolutionMethod checks that validateProviderConfig
// rejects an unknown resolutionMethod, and accepts the three valid values and a
// missing one. The check runs before the webhook calls the OVH API.
func TestValidateProviderConfigResolutionMethod(t *testing.T) {
	s := &ovhDNSProviderSolver{}

	config := func(method string) *ovhDNSProviderConfig {
		return &ovhDNSProviderConfig{
			Endpoint:                  "ovh-eu",
			AuthenticationMethod:      "application",
			ResolutionMethod:          method,
			ApplicationKeyRef:         corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationKey"}},
			ApplicationSecretRef:      corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationSecret"}},
			ApplicationConsumerKeyRef: corev1.SecretKeySelector{LocalObjectReference: corev1.LocalObjectReference{Name: "applicationConsumerKey"}},
		}
	}

	// Stability: a missing resolutionMethod is valid, for backward compatibility.
	for _, method := range []string{"", "dnsOnly", "apiOnly", "apiThenDns"} {
		if err := s.validateProviderConfig(config(method), false); err != nil {
			t.Errorf("expected no error for resolutionMethod %q, got %v", method, err)
		}
	}

	// Security: an unknown resolutionMethod is rejected with a clear message.
	for _, method := range []string{"foo", "dnsonly", "ApiThenDns", "api ", "only"} {
		err := s.validateProviderConfig(config(method), false)
		if err == nil {
			t.Errorf("expected an error for resolutionMethod %q, got nil", method)
			continue
		}
		if !strings.Contains(err.Error(), "invalid value for resolution method") {
			t.Errorf("expected a resolution method error for %q, got %q", method, err.Error())
		}
	}
}

// `TestZoneLookupName` checks the name the webhook searches in the zone list of
// the OVH API. `ResolvedFQDN` holds the CNAME target of the challenge, so it wins
// over `DNSName`, and both are stripped of their trailing dot.
func TestZoneLookupName(t *testing.T) {
	tests := []struct {
		name     string
		dnsName  string
		resolved string
		want     string
	}{
		{name: "resolved FQDN is used", dnsName: "www.example.com", resolved: "_acme-challenge.www.example.com.", want: "_acme-challenge.www.example.com"},
		{name: "dns name is used without a resolved FQDN", dnsName: "www.example.com.", want: "www.example.com"},
		{name: "resolved FQDN wins over the dns name", dnsName: "www.example.com", resolved: "_acme-challenge.example.net.", want: "_acme-challenge.example.net"},
		{name: "no name at all", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := &v1alpha1.ChallengeRequest{DNSName: tt.dnsName, ResolvedFQDN: tt.resolved}
			if got := zoneLookupName(ch); got != tt.want {
				t.Errorf("zoneLookupName() = %q, want %q", got, tt.want)
			}
		})
	}
}

// `TestLongestZone` checks how the webhook selects a zone in the list given by
// the OVH API. The longest match wins, and a match is only valid at a label
// boundary, so "le.com" never claims "example.com".
func TestLongestZone(t *testing.T) {
	tests := []struct {
		name  string
		zones []string
		fqdn  string
		want  string
	}{
		{name: "apex name matches its zone", zones: []string{"example.com"}, fqdn: "example.com", want: "example.com"},
		{name: "challenge name matches the zone", zones: []string{"example.com"}, fqdn: "_acme-challenge.example.com", want: "example.com"},
		{name: "nested subdomain matches the zone", zones: []string{"example.com"}, fqdn: "_acme-challenge.a.b.example.com", want: "example.com"},
		// Stability: the most specific zone wins, whatever the order in the API answer.
		{name: "longest zone wins", zones: []string{"example.com", "com", "web.example.com"}, fqdn: "_acme-challenge.web.example.com", want: "web.example.com"},
		{name: "longest zone wins with a reversed list", zones: []string{"web.example.com", "web", "example.com"}, fqdn: "_acme-challenge.web.example.com", want: "web.example.com"},
		{name: "zone is matched whatever its order", zones: []string{"com", "example.com"}, fqdn: "_acme-challenge.example.com", want: "example.com"},
		// Stability: the OVH API may answer zone names with a trailing dot.
		{name: "zone with a trailing dot", zones: []string{"example.com."}, fqdn: "_acme-challenge.example.com", want: "example.com"},
		{name: "empty zones are ignored", zones: []string{"", "example.com"}, fqdn: "_acme-challenge.example.com", want: "example.com"},
		// Security: a name must end with the zone, at a label boundary.
		{name: "suffix at a non boundary is rejected", zones: []string{"le.com"}, fqdn: "_acme-challenge.example.com", want: ""},
		{name: "unrelated zone is rejected", zones: []string{"notexample.com"}, fqdn: "_acme-challenge.example.com", want: ""},
		{name: "zone deeper than the name is rejected", zones: []string{"deep.example.com"}, fqdn: "_acme-challenge.example.com", want: ""},
		{name: "no zone in the list", zones: nil, fqdn: "_acme-challenge.example.com", want: ""},
		// Security: an empty name matches nothing, even an empty zone entry.
		{name: "empty name gives no zone", zones: []string{"", "example.com"}, fqdn: "", want: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := longestZone(tt.zones, tt.fqdn); got != tt.want {
				t.Errorf("longestZone(%q, %q) = %q, want %q", tt.zones, tt.fqdn, got, tt.want)
			}
		})
	}
}

// `TestResolveZone` covers every `resolutionMethod` against a stub of the OVH API.
// The API lists "example.com", while cert-manager resolved "web.example.com", so
// each method gives a different zone.
func TestResolveZone(t *testing.T) {
	const (
		dnsZone = "web.example.com"
		apiZone = "example.com"
		fqdn    = "_acme-challenge.web.example.com."
	)

	tests := []struct {
		name             string
		resolutionMethod string
		apiZones         []string
		apiFails         bool
		resolvedZone     string
		want             string
		wantErr          bool
		errMsg           string
		// askedAPI tells whether the webhook should have called GET /domain/zone.
		askedAPI bool
	}{
		// `dnsOnly` never talks to the API for the zone.
		{name: "dnsOnly uses the zone resolved by cert-manager", resolutionMethod: "dnsOnly", resolvedZone: dnsZone + ".", want: dnsZone},
		{name: "an absent resolutionMethod behaves as dnsOnly", resolvedZone: dnsZone + ".", want: dnsZone},
		{name: "dnsOnly ignores a failing API", resolutionMethod: "dnsOnly", apiFails: true, resolvedZone: dnsZone + ".", want: dnsZone},
		{name: "dnsOnly keeps an empty resolved zone", resolutionMethod: "dnsOnly", want: ""},
		// `apiOnly` takes the zone from the API, even when cert-manager resolved another one.
		{name: "apiOnly uses the zone of the API", resolutionMethod: "apiOnly", resolvedZone: dnsZone + ".", want: apiZone, askedAPI: true},
		{name: "apiOnly fails when the API fails", resolutionMethod: "apiOnly", apiFails: true, resolvedZone: dnsZone + ".", wantErr: true, errMsg: "OVH API call failed: GET /domain/zone", askedAPI: true},
		{name: "apiOnly fails when no zone matches", resolutionMethod: "apiOnly", apiZones: []string{"other.net"}, resolvedZone: dnsZone + ".", wantErr: true, errMsg: "no OVH DNS zone found", askedAPI: true},
		{name: "apiOnly fails without a resolved zone and a failing API", resolutionMethod: "apiOnly", apiFails: true, wantErr: true, errMsg: "OVH API call failed", askedAPI: true},
		// `apiThenDns` prefers the API and falls back to the cert-manager zone.
		{name: "apiThenDns uses the zone of the API", resolutionMethod: "apiThenDns", resolvedZone: dnsZone + ".", want: apiZone, askedAPI: true},
		{name: "apiThenDns falls back when the API fails", resolutionMethod: "apiThenDns", apiFails: true, resolvedZone: dnsZone + ".", want: dnsZone, askedAPI: true},
		{name: "apiThenDns falls back when no zone matches", resolutionMethod: "apiThenDns", apiZones: []string{"other.net"}, resolvedZone: dnsZone + ".", want: dnsZone, askedAPI: true},
		{name: "apiThenDns fails when both sources give nothing", resolutionMethod: "apiThenDns", apiFails: true, wantErr: true, errMsg: "OVH API call failed", askedAPI: true},
		// Security: an unknown `resolutionMethod` is rejected before any API call.
		{name: "an unknown method is rejected", resolutionMethod: "nope", resolvedZone: dnsZone + ".", wantErr: true, errMsg: "invalid value for resolution method"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := fakeOVHAPI(t, fakeOVHOptions{failAll: tt.apiFails, zones: tt.apiZones})
			ovhClient, err := ovh.NewClient(server.URL, "app-key", "app-secret", "consumer-key")
			if err != nil {
				t.Fatalf("failed to create the OVH client: %v", err)
			}

			s := &ovhDNSProviderSolver{}
			cfg := &ovhDNSProviderConfig{ResolutionMethod: tt.resolutionMethod}
			ch := &v1alpha1.ChallengeRequest{DNSName: "web.example.com", ResolvedFQDN: fqdn, ResolvedZone: tt.resolvedZone}

			got, err := s.resolveZone(ovhClient, cfg, ch)
			if server.routeWasCalled("GET /domain/zone") != tt.askedAPI {
				t.Errorf("asked the OVH zone list = %t, want %t", server.routeWasCalled("GET /domain/zone"), tt.askedAPI)
			}
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got zone %q", got)
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("expected an error containing %q, got %q", tt.errMsg, err.Error())
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got != tt.want {
				t.Errorf("resolveZone() = %q, want %q", got, tt.want)
			}
		})
	}
}

// `TestPresentAndCleanUpResolutionMethod` runs `Present()` and `CleanUp()` end to end
// against a stub of the OVH API. The test checks the DNS zone the webhook wrote
// the TXT record on, which tells which resolver ran.
func TestPresentAndCleanUpResolutionMethod(t *testing.T) {
	const (
		// dnsZone is what cert-manager resolved, through DNS queries.
		dnsZone = "web.example.com"
		// apiZone is the zone listed by the OVH API.
		apiZone = "example.com"
		fqdn    = "_acme-challenge.web.example.com."
	)

	calls := []struct {
		name string
		call func(*ovhDNSProviderSolver, *v1alpha1.ChallengeRequest) error
	}{
		{name: "Present", call: (*ovhDNSProviderSolver).Present},
		{name: "CleanUp", call: (*ovhDNSProviderSolver).CleanUp},
	}

	tests := []struct {
		name             string
		resolutionMethod string
		apiZones         []string
		apiFails         bool
		// `apiZoneListFails` blocks GET /domain/zone only, like a credential that
		// may manage records but not read the zone list.
		apiZoneListFails bool
		// `wantZone` is the zone the webhook must have refreshed, empty when it
		// must have refreshed none.
		wantZone string
		wantErr  bool
		askedAPI bool
	}{
		{name: "dnsOnly writes on the cert-manager zone", resolutionMethod: "dnsOnly", wantZone: dnsZone},
		{name: "an absent resolutionMethod writes on the cert-manager zone", wantZone: dnsZone},
		{name: "apiOnly writes on the OVH API zone", resolutionMethod: "apiOnly", wantZone: apiZone, askedAPI: true},
		{name: "apiThenDns writes on the OVH API zone", resolutionMethod: "apiThenDns", wantZone: apiZone, askedAPI: true},
		{name: "apiThenDns writes on the cert-manager zone when the zone list fails", resolutionMethod: "apiThenDns", apiZoneListFails: true, wantZone: dnsZone, askedAPI: true},
		{name: "apiThenDns writes on the cert-manager zone when no zone matches", resolutionMethod: "apiThenDns", apiZones: []string{"other.net"}, wantZone: dnsZone, askedAPI: true},
		{name: "apiOnly writes nothing when the API fails", resolutionMethod: "apiOnly", apiFails: true, wantErr: true, askedAPI: true},
		{name: "apiOnly writes nothing when the zone list fails", resolutionMethod: "apiOnly", apiZoneListFails: true, wantErr: true, askedAPI: true},
		{name: "apiOnly writes nothing when no zone matches", resolutionMethod: "apiOnly", apiZones: []string{"other.net"}, wantErr: true, askedAPI: true},
	}

	for _, tt := range tests {
		for _, call := range calls {
			t.Run(tt.name+"/"+call.name, func(t *testing.T) {
				server := fakeOVHAPI(t, fakeOVHOptions{failAll: tt.apiFails, failZoneList: tt.apiZoneListFails, zones: tt.apiZones})
				s := solverWithOVHSecrets()
				ch := challengeFor(t, server.URL, tt.resolutionMethod, "web.example.com", fqdn, dnsZone+".")

				err := call.call(s, ch)
				if tt.wantErr {
					if err == nil {
						t.Fatal("expected an error, got nil")
					}
				} else if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}

				if server.routeWasCalled("GET /domain/zone") != tt.askedAPI {
					t.Errorf("asked the OVH zone list = %t, want %t", server.routeWasCalled("GET /domain/zone"), tt.askedAPI)
				}

				// Both functions refresh the zone they worked on, so the refresh
				// call tells which zone the webhook selected.
				refreshed := func(zone string) bool {
					return server.routeWasCalled("POST /domain/zone/" + zone + "/refresh")
				}
				if tt.wantZone == "" {
					if refreshed(dnsZone) || refreshed(apiZone) {
						t.Error("expected the webhook to refresh no zone")
					}
					return
				}
				if !refreshed(tt.wantZone) {
					t.Errorf("expected the webhook to refresh zone %q", tt.wantZone)
				}
				other := apiZone
				if tt.wantZone == apiZone {
					other = dnsZone
				}
				if refreshed(other) {
					t.Errorf("expected the webhook not to refresh zone %q", other)
				}
			})
		}
	}
}

// `TestResolverAPIErrorDelaySkipsNonAPIErrors` verifies that `Present()` and
// `CleanUp()` return errors that are not OVH API failures at once. An invalid
// `resolutionMethod` and a zone list without a match put no load on the OVH API,
// so the delay has nothing to protect. An API failure during the zone
// resolution still waits, even when the fallback has no zone either.
func TestResolverAPIErrorDelaySkipsNonAPIErrors(t *testing.T) {
	const delay = time.Second

	tests := []struct {
		name             string
		resolutionMethod string
		apiZones         []string
		apiFails         bool
		resolvedZone     string
		wantWait         bool
		errMsg           string
	}{
		{
			name:             "an invalid resolutionMethod returns at once",
			resolutionMethod: "nope",
			resolvedZone:     "web.example.com.",
			errMsg:           "invalid value for resolution method",
		},
		{
			name:             "a zone list without a match returns at once",
			resolutionMethod: "apiOnly",
			apiZones:         []string{"other.net"},
			resolvedZone:     "web.example.com.",
			errMsg:           "no OVH DNS zone found",
		},
		{
			name:             "apiThenDns waits when the API fails and cert-manager resolved no zone",
			resolutionMethod: "apiThenDns",
			apiFails:         true,
			wantWait:         true,
			errMsg:           "OVH API call failed",
		},
	}

	calls := []struct {
		name string
		call func(*ovhDNSProviderSolver, *v1alpha1.ChallengeRequest) error
	}{
		{name: "Present", call: (*ovhDNSProviderSolver).Present},
		{name: "CleanUp", call: (*ovhDNSProviderSolver).CleanUp},
	}

	for _, tt := range tests {
		for _, call := range calls {
			t.Run(tt.name+"/"+call.name, func(t *testing.T) {
				server := fakeOVHAPI(t, fakeOVHOptions{failAll: tt.apiFails, zones: tt.apiZones})
				s := solverWithOVHSecrets()
				s.resolverAPIErrorDelay = delay
				ch := challengeFor(t, server.URL, tt.resolutionMethod, "web.example.com", "_acme-challenge.web.example.com.", tt.resolvedZone)

				start := time.Now()
				err := call.call(s, ch)
				elapsed := time.Since(start)

				if err == nil || !strings.Contains(err.Error(), tt.errMsg) {
					t.Fatalf("expected an error containing %q, got %v", tt.errMsg, err)
				}
				if tt.wantWait && elapsed < delay {
					t.Errorf("expected the error after at least %s, got it after %s", delay, elapsed)
				}
				if !tt.wantWait && elapsed >= delay {
					t.Errorf("expected no delay, took %s", elapsed)
				}
			})
		}
	}
}

// `TestResolveFailureNames` checks the domain and subdomain that the wait log
// reports when `resolveZone` fails. When cert-manager resolved no zone, the name
// the webhook looked for in the OVH API zone list takes the place of the
// domain.
func TestResolveFailureNames(t *testing.T) {
	tests := []struct {
		name          string
		dnsName       string
		resolvedFQDN  string
		resolvedZone  string
		wantDomain    string
		wantSubDomain string
	}{
		{name: "the resolved zone gives the domain", resolvedFQDN: "_acme-challenge.web.example.com.", resolvedZone: "web.example.com.", wantDomain: "web.example.com", wantSubDomain: "_acme-challenge"},
		{name: "an empty resolved zone falls back to the lookup name", dnsName: "web.example.com", resolvedFQDN: "_acme-challenge.web.example.com.", wantDomain: "_acme-challenge.web.example.com", wantSubDomain: ""},
		{name: "no name at all", wantDomain: "", wantSubDomain: ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ch := &v1alpha1.ChallengeRequest{DNSName: tt.dnsName, ResolvedFQDN: tt.resolvedFQDN, ResolvedZone: tt.resolvedZone}
			domain, subDomain := resolveFailureNames(ch)
			if domain != tt.wantDomain || subDomain != tt.wantSubDomain {
				t.Errorf("resolveFailureNames() = (%q, %q), want (%q, %q)", domain, subDomain, tt.wantDomain, tt.wantSubDomain)
			}
		})
	}
}
