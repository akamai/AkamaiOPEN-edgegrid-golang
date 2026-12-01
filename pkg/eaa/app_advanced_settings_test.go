package eaa

import (
	"encoding/json"
	"testing"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCookieDomains_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input     string
		expected  CookieDomains
		withError func(*testing.T, error)
	}{
		"list": {
			input:    `["a.example.com","b.example.com"]`,
			expected: CookieDomains{"a.example.com", "b.example.com"},
		},
		"empty list": {
			input:    `[]`,
			expected: CookieDomains{},
		},
		"single string": {
			input:    `"a.example.com"`,
			expected: CookieDomains{"a.example.com"},
		},
		"empty string": {
			input:    `""`,
			expected: nil,
		},
		"null": {
			input:    `null`,
			expected: nil,
		},
		"invalid type": {
			input: `5`,
			withError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "cookie_domain: expected a string or a list of strings: json: cannot unmarshal number into Go value of type []string")
				var typeErr *json.UnmarshalTypeError
				assert.ErrorAs(t, err, &typeErr)
			},
		},
		"list with a non-string element": {
			input: `["a.example.com", 5]`,
			withError: func(t *testing.T, err error) {
				assert.EqualError(t, err, "cookie_domain: expected a string or a list of strings: json: cannot unmarshal number into Go value of type string")
			},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var result CookieDomains
			err := json.Unmarshal([]byte(tc.input), &result)
			if tc.withError != nil {
				tc.withError(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestAdvancedSettings_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input    string
		expected AdvancedSettings
	}{
		"new fields": {
			input: `{
				"allow_periods_in_header": "true",
				"awp_group_mode": "false",
				"eb_check_enabled": "true",
				"icmp_enabled": "false",
				"jwt_claim_mapping": [{"claim_name": "groups", "ui_only_key": "kept"}],
				"jwt_claim_mapping_enabled": "true",
				"jwt_header": "X-JWT",
				"jwt_is_bearer": "off",
				"kerberos_negotiate_once": "on",
				"keyed_keepalive_enable": "true",
				"proxy_buffer_size_kb": "16",
				"proxy_disable_clipboard": "true",
				"rate_limit": "off",
				"remote_spark_microphone": "true"
			}`,
			expected: AdvancedSettings{
				AllowPeriodsInHeader:   "true",
				AWPGroupMode:           "false",
				EBCheckEnabled:         "true",
				ICMPEnabled:            "false",
				JWTClaimMapping:        []map[string]any{{"claim_name": "groups", "ui_only_key": "kept"}},
				JWTClaimMappingEnabled: "true",
				JWTHeader:              "X-JWT",
				JWTIsBearer:            "off",
				KerberosNegotiateOnce:  "on",
				KeyedKeepaliveEnable:   "true",
				ProxyBufferSizeKB:      16,
				ProxyDisableClipboard:  "true",
				RateLimit:              "off",
				RemoteSparkMicrophone:  "true",
			},
		},
		"cookie_domain as a single string": {
			input:    `{"cookie_domain":"a.example.com"}`,
			expected: AdvancedSettings{CookieDomain: CookieDomains{"a.example.com"}},
		},
		"x_wapp_pool_size as a number": {
			input:    `{"x_wapp_pool_size":20}`,
			expected: AdvancedSettings{XWappPoolSize: 20},
		},
		"request_parameters as an object": {
			input:    `{"request_parameters":{"param":"value"}}`,
			expected: AdvancedSettings{RequestParameters: map[string]any{"param": "value"}},
		},
		"request_parameters null": {
			input:    `{"request_parameters":null}`,
			expected: AdvancedSettings{},
		},
		"empty and null clearable strings": {
			input:    `{"keytab":"","jwt_issuers":null,"idp_idle_expiry":"","idp_max_expiry":null}`,
			expected: AdvancedSettings{Keytab: ptr.To(""), IDPIdleExpiry: ptr.To("")},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var result AdvancedSettings
			require.NoError(t, json.Unmarshal([]byte(tc.input), &result))
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestAdvancedSettings_MarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input AdvancedSettings
		// expected maps keys to their raw JSON; "" means the key is omitted.
		expected map[string]string
	}{
		"new fields": {
			input: AdvancedSettings{
				AllowPeriodsInHeader:   "true",
				AWPGroupMode:           "false",
				EBCheckEnabled:         "true",
				ICMPEnabled:            "false",
				JWTClaimMapping:        []map[string]any{{"claim_name": "groups", "ui_only_key": "kept"}},
				JWTClaimMappingEnabled: "true",
				JWTHeader:              "X-JWT",
				JWTIsBearer:            "off",
				KerberosNegotiateOnce:  "on",
				KeyedKeepaliveEnable:   "true",
				ProxyBufferSizeKB:      16,
				ProxyDisableClipboard:  "true",
				RateLimit:              "off",
				RemoteSparkMicrophone:  "true",
			},
			expected: map[string]string{
				"allow_periods_in_header":   `"true"`,
				"awp_group_mode":            `"false"`,
				"eb_check_enabled":          `"true"`,
				"icmp_enabled":              `"false"`,
				"jwt_claim_mapping":         `[{"claim_name":"groups","ui_only_key":"kept"}]`,
				"jwt_claim_mapping_enabled": `"true"`,
				"jwt_header":                `"X-JWT"`,
				"jwt_is_bearer":             `"off"`,
				"kerberos_negotiate_once":   `"on"`,
				"keyed_keepalive_enable":    `"true"`,
				"proxy_buffer_size_kb":      `"16"`,
				"proxy_disable_clipboard":   `"true"`,
				"rate_limit":                `"off"`,
				"remote_spark_microphone":   `"true"`,
			},
		},
		"zero values are omitted": {
			input: AdvancedSettings{},
			expected: map[string]string{
				"allow_periods_in_header":   "",
				"app_auth":                  "",
				"awp_group_mode":            "",
				"eb_check_enabled":          "",
				"icmp_enabled":              "",
				"jwt_claim_mapping":         "",
				"jwt_claim_mapping_enabled": "",
				"jwt_header":                "",
				"jwt_is_bearer":             "",
				"kerberos_negotiate_once":   "",
				"keyed_keepalive_enable":    "",
				"proxy_buffer_size_kb":      "",
				"proxy_disable_clipboard":   "",
				"rate_limit":                "",
				"remote_spark_microphone":   "",
				"x_wapp_pool_size":          "",
				"cookie_domain":             `null`,
			},
		},
		"app_auth is sent when set": {
			input:    AdvancedSettings{AppAuth: "none"},
			expected: map[string]string{"app_auth": `"none"`},
		},
		"cookie_domain list": {
			input:    AdvancedSettings{CookieDomain: CookieDomains{"a.example.com", "b.example.com"}},
			expected: map[string]string{"cookie_domain": `["a.example.com","b.example.com"]`},
		},
		"cookie_domain empty list clears domains": {
			input:    AdvancedSettings{CookieDomain: CookieDomains{}},
			expected: map[string]string{"cookie_domain": `[]`},
		},
		"jwt_claim_mapping empty list clears mappings": {
			input:    AdvancedSettings{JWTClaimMapping: []map[string]any{}},
			expected: map[string]string{"jwt_claim_mapping": `[]`},
		},
		"x_wapp_pool_size": {
			input:    AdvancedSettings{XWappPoolSize: 20},
			expected: map[string]string{"x_wapp_pool_size": `"20"`},
		},
		"unset clearable strings and lists are omitted": {
			input: AdvancedSettings{},
			expected: map[string]string{
				"keytab":               "",
				"preauth_enforce_url":  "",
				"rdp_window_width":     "",
				"single_host_fqdn":     "",
				"jwt_issuers":          "",
				"form_post_url":        "",
				"custom_headers":       "",
				"form_post_attributes": "",
				"rdp_remote_apps":      "",
			},
		},
		"empty clearable strings and lists are sent to clear them": {
			input: AdvancedSettings{
				Keytab:             ptr.To(""),
				PreauthEnforceURL:  ptr.To(""),
				RDPWindowWidth:     ptr.To(""),
				SingleHostFQDN:     ptr.To(""),
				JWTIssuers:         ptr.To(""),
				FormPostURL:        ptr.To(""),
				CustomHeaders:      []CustomHeader{},
				FormPostAttributes: []string{},
				RDPRemoteApps:      []RemoteApp{},
			},
			expected: map[string]string{
				"keytab":               `""`,
				"preauth_enforce_url":  `""`,
				"rdp_window_width":     `""`,
				"single_host_fqdn":     `""`,
				"jwt_issuers":          `""`,
				"form_post_url":        `""`,
				"custom_headers":       `[]`,
				"form_post_attributes": `[]`,
				"rdp_remote_apps":      `[]`,
			},
		},
		"idp expiry values are sent as strings, and as null when unset": {
			input: AdvancedSettings{IDPIdleExpiry: ptr.To("3600")},
			expected: map[string]string{
				"idp_idle_expiry": `"3600"`,
				"idp_max_expiry":  `null`,
			},
		},
		"request_parameters are sent as an object": {
			input:    AdvancedSettings{RequestParameters: map[string]any{"param": "value"}},
			expected: map[string]string{"request_parameters": `{"param":"value"}`},
		},
		"unset request_parameters are sent as null": {
			input:    AdvancedSettings{},
			expected: map[string]string{"request_parameters": `null`},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			body, err := json.Marshal(tc.input)
			require.NoError(t, err)
			var result map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(body, &result))
			for key, expected := range tc.expected {
				if expected == "" {
					assert.NotContains(t, result, key)
					continue
				}
				assert.JSONEq(t, expected, string(result[key]), key)
			}
		})
	}
}
