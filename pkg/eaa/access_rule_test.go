package eaa

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestACLSetting_Validate(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		setting     ACLSetting
		expectError bool
		errorText   string
	}{
		"valid setting with IS operator and URL type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingURL,
				Value:    "/admin/*",
			},
			expectError: false,
		},
		"valid setting with IS_NOT operator and GROUP type": {
			setting: ACLSetting{
				Operator: OperatorIsNot,
				Type:     AccessRuleSettingGroup,
				Value:    "admin-group",
			},
			expectError: false,
		},
		"valid setting with USER type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingUser,
				Value:    "john.doe@example.com",
			},
			expectError: false,
		},
		"valid setting with CLIENTIP type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingClientIP,
				Value:    "192.168.1.0/24",
			},
			expectError: false,
		},
		"valid setting with COUNTRY type": {
			setting: ACLSetting{
				Operator: OperatorIsNot,
				Type:     AccessRuleSettingCountry,
				Value:    "US",
			},
			expectError: false,
		},
		"valid setting with TIME type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingTime,
				Value:    "09:00-17:00",
			},
			expectError: false,
		},
		"valid setting with METHOD type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingMethod,
				Value:    "GET",
			},
			expectError: false,
		},
		"valid setting with BROWSER type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingBrowser,
				Value:    "safari 6.0",
			},
			expectError: false,
		},
		"valid setting with OS type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingOS,
				Value:    "Windows",
			},
			expectError: false,
		},
		"valid setting with DEVICE type": {
			setting: ACLSetting{
				Operator: OperatorIsNot,
				Type:     AccessRuleSettingDevice,
				Value:    "IPhone",
			},
			expectError: false,
		},
		"valid setting with EAAClientAppHost type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingEAAClientAppHost,
				Value:    "app.example.com",
			},
			expectError: false,
		},
		"valid setting with EAAClientAppPort type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingEAAClientAppPort,
				Value:    "443",
			},
			expectError: false,
		},
		"valid setting with EAAClientAppProtocol type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingEAAClientAppProtocol,
				Value:    "tcp",
			},
			expectError: false,
		},
		"valid setting with DevicePostureRiskAssessment type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingDevicePosture,
				Value:    "2",
			},
			expectError: false,
		},
		"valid setting with device_risk_tier type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingDeviceRiskTier,
				Value:    "high",
			},
			expectError: false,
		},
		"valid setting with device_risk_tag type": {
			setting: ACLSetting{
				Operator: OperatorIsNot,
				Type:     AccessRuleSettingDeviceRiskTag,
				Value:    "jailbroken",
			},
			expectError: false,
		},
		"invalid operator": {
			setting: ACLSetting{
				Operator: "INVALID_OPERATOR",
				Type:     AccessRuleSettingURL,
				Value:    "/test",
			},
			expectError: true,
			errorText:   "Operator: must be a valid value",
		},
		"invalid rule type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     "INVALID_TYPE",
				Value:    "test",
			},
			expectError: true,
			errorText:   "Type: must be a valid value",
		},
		"empty operator": {
			setting: ACLSetting{
				Operator: "",
				Type:     AccessRuleSettingURL,
				Value:    "/test",
			},
			expectError: true,
			errorText:   "Operator: cannot be blank",
		},
		"empty type": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     "",
				Value:    "/test",
			},
			expectError: true,
			errorText:   "Type: cannot be blank",
		},
		"empty value": {
			setting: ACLSetting{
				Operator: OperatorIs,
				Type:     AccessRuleSettingURL,
				Value:    "",
			},
			expectError: true,
			errorText:   "Value: cannot be blank",
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			err := tc.setting.Validate()

			if tc.expectError {
				assert.Error(t, err)
				if tc.errorText != "" {
					assert.Contains(t, err.Error(), tc.errorText)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAccessRule_CreateAccessRule(t *testing.T) {
	t.Parallel()

	mockResponseJSON := `{"action":1,"created_at":"2023-06-19T07:19:56.370497","description":null,"global_rule":false,"merge_global":true,"modified_at":"2023-06-19T07:20:19.750670Z","name":"aak-group-rule","resource_uri":{"href":"/api/v1/rules/NuAt1yMGSM6oKdEuMq4WbA","service":"/api/v1/services/qqoGNzqcSaqllAI6hiFa2w"},"rule_type":1,"settings":[{"operator":"==","type":"group","value":"group_name"}],"status":1,"uuid_url":"NuAt1yMGSM6oKdEuMq4WbA"}`

	expectedResponse := CreateAccessRuleResponse{
		Action:      1,
		Description: nil,
		GlobalRule:  false,
		MergeGlobal: true,
		ModifiedAt:  Timestamp{time.Date(2023, 6, 19, 7, 20, 19, 750670000, time.UTC)},
		Name:        "aak-group-rule",
		ResourceURI: RuleResourceURI{
			Href:    "/api/v1/rules/NuAt1yMGSM6oKdEuMq4WbA",
			Service: "/api/v1/services/qqoGNzqcSaqllAI6hiFa2w",
		},
		RuleType: 1,
		Settings: []ACLSetting{
			{Operator: "==", Type: "group", Value: "group_name"},
		},
		Status:  1,
		UUIDURL: "NuAt1yMGSM6oKdEuMq4WbA",
	}

	testCases := map[string]struct {
		params           CreateAccessRuleRequest
		mockStatusCode   int
		mockResponseBody string
		expectError      bool
		expectedError    error
		expectedResponse *CreateAccessRuleResponse
		validationField  string
		validateRequest  func(*testing.T, *http.Request)
	}{
		"successful create access rule": {
			params: CreateAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				ContractID:     "ctr_123",
				Body: RuleBody{
					Action:      1,
					Name:        "aak-group-rule",
					GlobalRule:  false,
					MergeGlobal: true,
					RuleType:    1,
					Settings: []ACLSetting{
						{Operator: OperatorIs, Type: AccessRuleSettingGroup, Value: "group_name"},
					},
					Status: 1,
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: mockResponseJSON,
			expectedResponse: &expectedResponse,
			validateRequest: func(t *testing.T, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/services/service-uuid-123/rules", r.URL.Path)
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))

				var requestBody RuleBody
				err := json.NewDecoder(r.Body).Decode(&requestBody)
				require.NoError(t, err)
				assert.Equal(t, "aak-group-rule", requestBody.Name)
				assert.Equal(t, int64(1), requestBody.Action)
				assert.Equal(t, int64(1), requestBody.RuleType)
				require.Len(t, requestBody.Settings, 1)
				assert.Equal(t, OperatorIs, requestBody.Settings[0].Operator)
				assert.Equal(t, AccessRuleSettingGroup, requestBody.Settings[0].Type)
				assert.Equal(t, "group_name", requestBody.Settings[0].Value)
			},
		},
		"create access rule with multiple settings": {
			params: CreateAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-456",
				Body: RuleBody{
					Action:      1,
					Name:        "Complex Rule",
					GlobalRule:  false,
					MergeGlobal: true,
					RuleType:    1,
					Settings: []ACLSetting{
						{Operator: OperatorIs, Type: AccessRuleSettingURL, Value: "/api/*"},
						{Operator: OperatorIsNot, Type: AccessRuleSettingGroup, Value: "api-users"},
					},
					Status: 1,
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: mockResponseJSON,
			expectedResponse: &expectedResponse,
		},
		"empty service UUID URL": {
			params: CreateAccessRuleRequest{
				Body: RuleBody{
					Action:      1,
					Name:        "Test Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			expectError:     true,
			expectedError:   ErrCreateAccessRule,
			validationField: "ServiceUUIDURL",
		},
		"empty body Name": {
			params: CreateAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				Body:           RuleBody{},
			},
			expectError:     true,
			expectedError:   ErrCreateAccessRule,
			validationField: "Name",
		},
		"server error during creation": {
			params: CreateAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-error",
				Body: RuleBody{
					Action:      1,
					Name:        "Test Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrCreateAccessRule,
		},
		"bad request error": {
			params: CreateAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-bad",
				Body: RuleBody{
					Action:      1,
					Name:        "Invalid Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			expectedError:  ErrCreateAccessRule,
		},
		"malformed JSON response": {
			params: CreateAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				Body: RuleBody{
					Action:      1,
					Name:        "Test Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `invalid json{`,
			expectError:      true,
			expectedError:    ErrCreateAccessRule,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.validateRequest != nil {
					tc.validateRequest(t, r)
				}

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockResponseBody != "" {
					mustWriteString(t, w, tc.mockResponseBody)
				}
			})
			defer server.Close()

			result, err := client.CreateAccessRule(context.Background(), tc.params)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.Nil(t, result)
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tc.expectedError != nil {
					assert.ErrorIs(t, err, tc.expectedError)
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tc.expectedResponse, result)
			}
		})
	}
}

func TestAccessRule_DeleteAccessRule(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		rule           AccessRule
		serviceUUIDURL string
		contractID     string
		mockStatusCode int
		expectError    bool
		withError      func(*testing.T, error)
	}{
		"delete access rule with OK status returns error": {
			rule: AccessRule{
				UUIDURL: "rule-uuid-123",
				Name:    "Test Rule",
			},
			serviceUUIDURL: "service-uuid-123",
			mockStatusCode: http.StatusOK,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, ErrDeleteAccessRule.Error())
			},
		},
		"successful delete with status 204": {
			rule: AccessRule{
				UUIDURL: "rule-uuid-456",
				Name:    "Another Rule",
			},
			serviceUUIDURL: "service-uuid-123",
			contractID:     "ctr_123",
			mockStatusCode: http.StatusNoContent,
			expectError:    false,
		},
		"empty rule UUID URL": {
			rule: AccessRule{
				UUIDURL: "",
				Name:    "Test Rule",
			},
			serviceUUIDURL: "service-uuid-123",
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "delete access rule failed")
			},
		},
		"empty service UUID URL": {
			rule: AccessRule{
				UUIDURL: "rule-uuid-123",
				Name:    "Test Rule",
			},
			serviceUUIDURL: "",
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "delete access rule failed")
			},
		},
		"rule not found": {
			rule: AccessRule{
				UUIDURL: "rule-uuid-notfound",
				Name:    "Non-existent Rule",
			},
			serviceUUIDURL: "service-uuid-123",
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "delete access rule failed")
			},
		},
		"server error during deletion": {
			rule: AccessRule{
				UUIDURL: "rule-uuid-error",
				Name:    "Error Rule",
			},
			serviceUUIDURL: "service-uuid-123",
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "delete access rule failed")
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			// Create mock client with test server
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "DELETE", r.Method)
				if tc.rule.UUIDURL != "" && tc.serviceUUIDURL != "" {
					expectedPath := "/crux/v1/mgmt-pop/services/" + tc.serviceUUIDURL + "/rules/" + tc.rule.UUIDURL
					assert.Equal(t, expectedPath, r.URL.Path)
				}
				if tc.contractID != "" {
					assert.Equal(t, tc.contractID, r.URL.Query().Get("contractId"))
				}

				w.WriteHeader(tc.mockStatusCode)
			})
			defer server.Close()

			// Execute function using new interface
			ctx := context.Background()
			params := DeleteAccessRuleRequest{
				ServiceUUIDURL: tc.serviceUUIDURL,
				RuleUUIDURL:    tc.rule.UUIDURL,
				ContractID:     tc.contractID,
			}
			err := client.DeleteAccessRule(ctx, params)

			// Assertions
			if tc.expectError {
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAccessRule_ModifyAccessRule(t *testing.T) {
	t.Parallel()

	mockResponseJSON := `{"action":1,"created_at":"2023-06-19T07:19:56.370497","description":null,"global_rule":false,"merge_global":true,"modified_at":"2023-06-22T04:09:09.709250Z","name":"aak-group-rule","resource_uri":{"href":"/api/v1/rules/NuAt1yMGSM6oKdEuMq4WbA","service":"/api/v1/services/qqoGNzqcSaqllAI6hiFa2w"},"rule_type":1,"settings":[{"operator":"==","type":"group","value":"group_name_changed"}],"status":1,"uuid_url":"NuAt1yMGSM6oKdEuMq4WbA"}`

	expectedResponse := ModifyAccessRuleResponse{
		Action:      1,
		Description: nil,
		GlobalRule:  false,
		MergeGlobal: true,
		ModifiedAt:  Timestamp{time.Date(2023, 6, 22, 4, 9, 9, 709250000, time.UTC)},
		Name:        "aak-group-rule",
		ResourceURI: RuleResourceURI{
			Href:    "/api/v1/rules/NuAt1yMGSM6oKdEuMq4WbA",
			Service: "/api/v1/services/qqoGNzqcSaqllAI6hiFa2w",
		},
		RuleType: 1,
		Settings: []ACLSetting{
			{Operator: "==", Type: "group", Value: "group_name_changed"},
		},
		Status:  1,
		UUIDURL: "NuAt1yMGSM6oKdEuMq4WbA",
	}

	testCases := map[string]struct {
		params           ModifyAccessRuleRequest
		mockStatusCode   int
		mockResponseBody string
		expectError      bool
		expectedError    error
		expectedResponse *ModifyAccessRuleResponse
		validationField  string
		validateRequest  func(*testing.T, *http.Request)
	}{
		"successful modify access rule": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				RuleUUIDURL:    "rule-uuid-123",
				ContractID:     "ctr_123",
				Body: RuleBody{
					Action:      1,
					Name:        "aak-group-rule",
					GlobalRule:  false,
					MergeGlobal: true,
					RuleType:    1,
					Settings: []ACLSetting{
						{Operator: OperatorIs, Type: AccessRuleSettingGroup, Value: "group_name_changed"},
					},
					Status: 1,
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: mockResponseJSON,
			expectedResponse: &expectedResponse,
			validateRequest: func(t *testing.T, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/services/service-uuid-123/rules/rule-uuid-123", r.URL.Path)
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))

				var requestBody RuleBody
				err := json.NewDecoder(r.Body).Decode(&requestBody)
				require.NoError(t, err)
				assert.Equal(t, "aak-group-rule", requestBody.Name)
				assert.Equal(t, int64(1), requestBody.Action)
				assert.Equal(t, int64(1), requestBody.RuleType)
				require.Len(t, requestBody.Settings, 1)
				assert.Equal(t, "group_name_changed", requestBody.Settings[0].Value)
			},
		},
		"empty settings are sent to remove all conditions": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				RuleUUIDURL:    "rule-uuid-123",
				Body:           RuleBody{Action: 1, Name: "aak-group-rule", RuleType: 1, Settings: []ACLSetting{}, Status: 1},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: mockResponseJSON,
			expectedResponse: &expectedResponse,
			validateRequest: func(t *testing.T, r *http.Request) {
				var requestBody map[string]json.RawMessage
				require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
				require.Contains(t, requestBody, "settings")
				assert.JSONEq(t, `[]`, string(requestBody["settings"]))
			},
		},
		"nil settings are omitted to keep the existing conditions": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				RuleUUIDURL:    "rule-uuid-123",
				Body:           RuleBody{Action: 1, Name: "aak-group-rule", RuleType: 1, Status: 1},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: mockResponseJSON,
			expectedResponse: &expectedResponse,
			validateRequest: func(t *testing.T, r *http.Request) {
				var requestBody map[string]json.RawMessage
				require.NoError(t, json.NewDecoder(r.Body).Decode(&requestBody))
				assert.NotContains(t, requestBody, "settings")
			},
		},
		"empty rule UUID URL": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				Body: RuleBody{
					Action:      1,
					Name:        "Test Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			expectError:     true,
			expectedError:   ErrModifyAccessRule,
			validationField: "RuleUUIDURL",
		},
		"empty service UUID URL": {
			params: ModifyAccessRuleRequest{
				RuleUUIDURL: "rule-uuid-123",
				Body: RuleBody{
					Action:      1,
					Name:        "Test Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			expectError:     true,
			expectedError:   ErrModifyAccessRule,
			validationField: "ServiceUUIDURL",
		},
		"empty body Name": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				RuleUUIDURL:    "rule-uuid-123",
				Body:           RuleBody{},
			},
			expectError:     true,
			expectedError:   ErrModifyAccessRule,
			validationField: "Name",
		},
		"server error during modification": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				RuleUUIDURL:    "rule-uuid-error",
				Body: RuleBody{
					Action:      1,
					Name:        "Error Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrModifyAccessRule,
		},
		"rule not found during modification": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				RuleUUIDURL:    "rule-uuid-notfound",
				Body: RuleBody{
					Action:      1,
					Name:        "Non-existent Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			expectedError:  ErrModifyAccessRule,
		},
		"malformed JSON response": {
			params: ModifyAccessRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				RuleUUIDURL:    "rule-uuid-123",
				Body: RuleBody{
					Action:      1,
					Name:        "Test Rule",
					GlobalRule:  true,
					MergeGlobal: true,
					RuleType:    1,
					Status:      1,
				},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `invalid json{`,
			expectError:      true,
			expectedError:    ErrModifyAccessRule,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.validateRequest != nil {
					tc.validateRequest(t, r)
				}

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockResponseBody != "" {
					mustWriteString(t, w, tc.mockResponseBody)
				}
			})
			defer server.Close()

			result, err := client.ModifyAccessRule(context.Background(), tc.params)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.Nil(t, result)
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tc.expectedError != nil {
					assert.ErrorIs(t, err, tc.expectedError)
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tc.expectedResponse, result)
			}
		})
	}
}

func TestACLSetting_UnmarshalJSON(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		input    string
		expected ACLSetting
	}{
		"string value": {
			input:    `{"operator":"==","type":"group","value":"R&D"}`,
			expected: ACLSetting{Operator: "==", Type: "group", Value: "R&D"},
		},
		"number value": {
			input:    `{"operator":"==","type":"DevicePostureRiskAssessment","value":2}`,
			expected: ACLSetting{Operator: "==", Type: AccessRuleSettingDevicePosture, Value: "2"},
		},
		"object value": {
			input:    `{"operator":"==","type":"time","value":{"from":"09:00","to":"17:00"}}`,
			expected: ACLSetting{Operator: "==", Type: "time", Value: `{"from":"09:00","to":"17:00"}`},
		},
		"null value": {
			input:    `{"operator":"==","type":"time","value":null}`,
			expected: ACLSetting{Operator: "==", Type: "time"},
		},
	}

	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			var result ACLSetting
			require.NoError(t, json.Unmarshal([]byte(tc.input), &result))
			assert.Equal(t, tc.expected, result)
		})
	}
}

func TestAppService_ModifyRule(t *testing.T) {
	t.Parallel()

	// The API answers with the service: status is "on" or "off" and settings is an object.
	mockResponseJSON := `{"description":null,"name":"Access Control","service_type":6,"settings":{},"status":"on","uuid_url":"b-IAzsVvQfeTT5DTEiXZuw"}`

	expectedResponse := ModifyRuleResponse{
		Name:        "Access Control",
		ServiceType: ServiceTypeAccessCtrlInt,
		Settings:    map[string]any{},
		Status:      RuleOn,
		UUIDURL:     "b-IAzsVvQfeTT5DTEiXZuw",
	}

	testCases := map[string]struct {
		params           ModifyRuleRequest
		mockStatusCode   int
		mockResponseBody string
		expectError      bool
		expectedError    error
		expectedResponse *ModifyRuleResponse
		validationField  string
		validateRequest  func(*testing.T, *http.Request)
	}{
		"successful enable service": {
			params: ModifyRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				ContractID:     "ctr_123",
				Body:           ServiceBody{Name: "Access Control", Status: RuleOn},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: mockResponseJSON,
			expectedResponse: &expectedResponse,
			validateRequest: func(t *testing.T, r *http.Request) {
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/services/service-uuid-123", r.URL.Path)
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))

				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				assert.JSONEq(t, `{"name":"Access Control","status":"on"}`, string(body))
			},
		},
		"successful disable service without a name": {
			params: ModifyRuleRequest{
				ServiceUUIDURL: "service-uuid-456",
				Body:           ServiceBody{Status: RuleOff},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `{"description":null,"name":"Access Control","service_type":6,"settings":null,"status":"off","uuid_url":"service-uuid-456"}`,
			expectedResponse: &ModifyRuleResponse{
				Name:        "Access Control",
				ServiceType: ServiceTypeAccessCtrlInt,
				Status:      RuleOff,
				UUIDURL:     "service-uuid-456",
			},
			validateRequest: func(t *testing.T, r *http.Request) {
				body, err := io.ReadAll(r.Body)
				require.NoError(t, err)
				assert.JSONEq(t, `{"status":"off"}`, string(body))
			},
		},
		"empty service UUID URL": {
			params: ModifyRuleRequest{
				Body: ServiceBody{Status: RuleOn},
			},
			expectError:     true,
			expectedError:   ErrModifyRule,
			validationField: "ServiceUUIDURL",
		},
		"missing status": {
			params: ModifyRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				Body:           ServiceBody{Name: "Access Control"},
			},
			expectError:     true,
			expectedError:   ErrModifyRule,
			validationField: "Status",
		},
		"status the API doesn't accept": {
			params: ModifyRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				Body:           ServiceBody{Status: "enabled"},
			},
			expectError:     true,
			expectedError:   ErrModifyRule,
			validationField: "Status",
		},
		"server error during enable": {
			params: ModifyRuleRequest{
				ServiceUUIDURL: "service-uuid-error",
				Body:           ServiceBody{Status: RuleOn},
			},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrModifyRule,
		},
		"bad request error": {
			params: ModifyRuleRequest{
				ServiceUUIDURL: "service-uuid-bad",
				Body:           ServiceBody{Status: RuleOff},
			},
			mockStatusCode: http.StatusBadRequest,
			expectError:    true,
			expectedError:  ErrModifyRule,
		},
		"malformed JSON response": {
			params: ModifyRuleRequest{
				ServiceUUIDURL: "service-uuid-123",
				Body:           ServiceBody{Status: RuleOn},
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `invalid json{`,
			expectError:      true,
			expectedError:    ErrModifyRule,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				if tc.validateRequest != nil {
					tc.validateRequest(t, r)
				}

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockResponseBody != "" {
					mustWriteString(t, w, tc.mockResponseBody)
				}
			})
			defer server.Close()

			result, err := client.ModifyRule(context.Background(), tc.params)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.Nil(t, result)
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tc.expectedError != nil {
					assert.ErrorIs(t, err, tc.expectedError)
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tc.expectedResponse, result)
			}
		})
	}
}

func TestGetACLService(t *testing.T) {
	t.Parallel()

	mockResponseJSON := `{"objects":[{"service":{"uuid_url":"service-uuid-acl","name":"Access Control","service_type":6,"status":"enabled"},"status":1,"uuid_url":"service-uuid-acl"},{"service":{"uuid_url":"service-uuid-waf","name":"WAF","service_type":1,"status":"disabled"},"status":0,"uuid_url":"service-uuid-waf"}]}`

	expectedResponse := GetACLServiceResponse{
		Objects: []GetACLServiceObject{
			{
				Service: AppService{
					UUIDURL:     "service-uuid-acl",
					Name:        "Access Control",
					ServiceType: ServiceTypeAccessCtrlInt,
					Status:      "enabled",
				},
				Status:  1,
				UUIDURL: "service-uuid-acl",
			},
			{
				Service: AppService{
					UUIDURL:     "service-uuid-waf",
					Name:        "WAF",
					ServiceType: 1,
					Status:      "disabled",
				},
				Status:  0,
				UUIDURL: "service-uuid-waf",
			},
		},
	}

	testCases := map[string]struct {
		params           GetACLServiceRequest
		mockStatusCode   int
		mockResponseBody string
		expectError      bool
		expectedError    error
		expectedResponse *GetACLServiceResponse
		validationField  string
		expectedLimit    string
		expectedOffset   string
	}{
		"successful get ACL service": {
			params: GetACLServiceRequest{
				AppUUIDURL: "app-uuid-123",
				ContractID: "ctr_123",
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: mockResponseJSON,
			expectedResponse: &expectedResponse,
		},
		"with limit, offset and contract ID": {
			params: GetACLServiceRequest{
				AppUUIDURL: "app-uuid-123",
				ContractID: "ctr_123",
				Limit:      25,
				Offset:     50,
			},
			expectedLimit:    "25",
			expectedOffset:   "50",
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `{"meta":{"limit":25,"offset":50,"total_count":50,"next":null,"previous":"/crux/v1/mgmt-pop/apps/app-uuid-123/services?limit=25&offset=25"},"objects":[]}`,
			expectedResponse: &GetACLServiceResponse{
				Meta:    PaginationMeta{Limit: 25, Offset: 50, TotalCount: 50, Previous: ptr.To("/crux/v1/mgmt-pop/apps/app-uuid-123/services?limit=25&offset=25")},
				Objects: []GetACLServiceObject{},
			},
		},
		"negative limit": {
			params:          GetACLServiceRequest{AppUUIDURL: "app-uuid-123", Limit: -1},
			expectError:     true,
			expectedError:   ErrGetAppServices,
			validationField: "Limit: must be no less than 0",
		},
		"negative offset": {
			params:          GetACLServiceRequest{AppUUIDURL: "app-uuid-123", Offset: -1},
			expectError:     true,
			expectedError:   ErrGetAppServices,
			validationField: "Offset: must be no less than 0",
		},
		"empty app UUID URL": {
			params:          GetACLServiceRequest{},
			expectError:     true,
			expectedError:   ErrGetAppServices,
			validationField: "AppUUIDURL",
		},
		"server error": {
			params: GetACLServiceRequest{
				AppUUIDURL: "app-uuid-error",
			},
			mockStatusCode: http.StatusInternalServerError,
			expectError:    true,
			expectedError:  ErrGetAppServices,
		},
		"not found error": {
			params: GetACLServiceRequest{
				AppUUIDURL: "app-uuid-notfound",
			},
			mockStatusCode: http.StatusNotFound,
			expectError:    true,
			expectedError:  ErrGetAppServices,
		},
		"malformed JSON response": {
			params: GetACLServiceRequest{
				AppUUIDURL: "app-uuid-malformed",
			},
			mockStatusCode:   http.StatusOK,
			mockResponseBody: `{"objects":`,
			expectError:      true,
			expectedError:    ErrGetAppServices,
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				if tc.params.AppUUIDURL != "" {
					assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+tc.params.AppUUIDURL+"/services", r.URL.Path)
				}
				if tc.params.ContractID != "" {
					assert.Equal(t, tc.params.ContractID, r.URL.Query().Get("contractId"))
				}
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, tc.expectedLimit, r.URL.Query().Get("limit"))
				assert.Equal(t, tc.expectedOffset, r.URL.Query().Get("offset"))

				w.WriteHeader(tc.mockStatusCode)
				if tc.mockResponseBody != "" {
					mustWriteString(t, w, tc.mockResponseBody)
				}
			})
			defer server.Close()

			result, err := client.GetACLService(context.Background(), tc.params)

			if tc.validationField != "" {
				requireValidationError(t, err, tc.expectedError, tc.validationField)
				assert.Nil(t, result)
				return
			}

			if tc.expectError {
				assert.Error(t, err)
				assert.Nil(t, result)
				if tc.expectedError != nil {
					assert.ErrorIs(t, err, tc.expectedError)
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, result)
				assert.Equal(t, tc.expectedResponse, result)
			}
		})
	}
}

func TestGetAccessControlRules(t *testing.T) {
	t.Parallel()
	testCases := map[string]struct {
		serviceUUIDURL string
		contractID     string
		limit          int64
		offset         int64
		expectedLimit  string
		expectedOffset string
		mockStatusCode int
		responseBody   string
		expectError    bool
		withError      func(*testing.T, error)
		expectedResult *ListAccessControlRulesResponse
	}{
		"successful get access control rules": {
			serviceUUIDURL: "service-uuid-123",
			contractID:     "ctr_123",
			mockStatusCode: http.StatusOK,
			responseBody: `{
				"objects": [
					{
						"name": "Block Admin Access",
						"status": 1,
						"uuid_url": "rule-uuid-1",
						"settings": [
							{"operator":"==","type":"url","value":"/admin/*"}
						]
					},
					{
						"name": "Allow API Access",
						"status": 1,
						"uuid_url": "rule-uuid-2",
						"settings": [
							{"operator":"==","type":"url","value":"/api/*"},
							{"operator":"==","type":"group","value":"api-users"}
						]
					}
				]
			}`,
			expectError: false,
			expectedResult: &ListAccessControlRulesResponse{ACLRules: []AccessRule{
				{Name: "Block Admin Access", Status: AdminStateEnabled, UUIDURL: "rule-uuid-1", Settings: []ACLSetting{{Operator: OperatorIs, Type: AccessRuleSettingURL, Value: "/admin/*"}}},
				{Name: "Allow API Access", Status: AdminStateEnabled, UUIDURL: "rule-uuid-2", Settings: []ACLSetting{{Operator: OperatorIs, Type: AccessRuleSettingURL, Value: "/api/*"}, {Operator: OperatorIs, Type: AccessRuleSettingGroup, Value: "api-users"}}},
			}},
		},
		"empty rules response": {
			serviceUUIDURL: "service-uuid-empty",
			mockStatusCode: http.StatusOK,
			responseBody:   `{"objects":[]}`,
			expectError:    false,
			expectedResult: &ListAccessControlRulesResponse{ACLRules: []AccessRule{}},
		},
		"single rule with multiple settings": {
			serviceUUIDURL: "service-uuid-complex",
			mockStatusCode: http.StatusOK,
			responseBody: `{
				"objects": [
					{
						"name": "Complex Rule",
						"status": 1,
						"uuid_url": "rule-uuid-complex",
						"settings": [
							{"operator":"==","type":"url","value":"/secure/*"},
							{"operator":"!=","type":"clientip","value":"192.168.1.0/24"},
							{"operator":"==","type":"time","value":"09:00-17:00"}
						]
					}
				]
			}`,
			expectError: false,
			expectedResult: &ListAccessControlRulesResponse{ACLRules: []AccessRule{
				{Name: "Complex Rule", Status: AdminStateEnabled, UUIDURL: "rule-uuid-complex", Settings: []ACLSetting{{Operator: OperatorIs, Type: AccessRuleSettingURL, Value: "/secure/*"}, {Operator: OperatorIsNot, Type: AccessRuleSettingClientIP, Value: "192.168.1.0/24"}, {Operator: OperatorIs, Type: AccessRuleSettingTime, Value: "09:00-17:00"}}},
			}},
		},
		"with limit, offset and contract ID": {
			serviceUUIDURL: "service-uuid-123",
			contractID:     "ctr_123",
			limit:          25,
			offset:         50,
			expectedLimit:  "25",
			expectedOffset: "50",
			mockStatusCode: http.StatusOK,
			responseBody:   `{"meta":{"limit":25,"offset":50,"total_count":50,"next":null,"previous":"/crux/v1/mgmt-pop/services/service-uuid-123/rules?limit=25&offset=25"},"objects":[]}`,
			expectedResult: &ListAccessControlRulesResponse{
				Meta:     PaginationMeta{Limit: 25, Offset: 50, TotalCount: 50, Previous: ptr.To("/crux/v1/mgmt-pop/services/service-uuid-123/rules?limit=25&offset=25")},
				ACLRules: []AccessRule{},
			},
		},
		"negative limit": {
			serviceUUIDURL: "service-uuid-123",
			limit:          -1,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrListAccessControlRules, "Limit: must be no less than 0")
			},
		},
		"negative offset": {
			serviceUUIDURL: "service-uuid-123",
			offset:         -1,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrListAccessControlRules, "Offset: must be no less than 0")
			},
		},
		"empty service UUID URL": {
			serviceUUIDURL: "",
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "list access control rules failed")
			},
		},
		"server error": {
			serviceUUIDURL: "service-uuid-error",
			mockStatusCode: http.StatusInternalServerError,
			responseBody:   `{"title":"Internal Server Error","detail":"get app services failed"}`,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "get app services failed")
			},
		},
		"unauthorized error": {
			serviceUUIDURL: "service-uuid-unauth",
			mockStatusCode: http.StatusUnauthorized,
			responseBody:   `{"title":"Unauthorized","detail":"get app services failed"}`,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "get app services failed")
			},
		},
		"not found error": {
			serviceUUIDURL: "service-uuid-notfound",
			mockStatusCode: http.StatusNotFound,
			responseBody:   `{"title":"Not Found","detail":"get app services failed"}`,
			expectError:    true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "get app services failed")
			},
		},
	}

	for testName, tc := range testCases {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			// Setup mock server
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "GET", r.Method)
				if tc.serviceUUIDURL != "" {
					expectedPath := "/crux/v1/mgmt-pop/services/" + tc.serviceUUIDURL + "/rules"
					assert.Equal(t, expectedPath, r.URL.Path)
				}
				if tc.contractID != "" {
					assert.Equal(t, tc.contractID, r.URL.Query().Get("contractId"))
				}
				assert.Equal(t, tc.expectedLimit, r.URL.Query().Get("limit"))
				assert.Equal(t, tc.expectedOffset, r.URL.Query().Get("offset"))

				w.WriteHeader(tc.mockStatusCode)
				if tc.responseBody != "" {
					mustWriteString(t, w, tc.responseBody)
				}
			})
			defer server.Close()

			// Execute function using new interface method
			ctx := context.Background()
			params := ListAccessControlRulesRequest{
				ServiceUUIDURL: tc.serviceUUIDURL,
				ContractID:     tc.contractID,
				Limit:          tc.limit,
				Offset:         tc.offset,
			}
			result, err := client.ListAccessControlRules(ctx, params)

			// Assertions
			if tc.expectError {
				assert.Error(t, err)
				if tc.withError != nil {
					tc.withError(t, err)
				}
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tc.expectedResult, result)
			}
		})
	}
}
