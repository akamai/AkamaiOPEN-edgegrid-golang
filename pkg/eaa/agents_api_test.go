package eaa

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/akamai/AkamaiOPEN-edgegrid-golang/v15/pkg/ptr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestListConnectors(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		handler   http.HandlerFunc
		params    *ListConnectorsRequest
		wantErr   bool
		withError func(*testing.T, error)
		wantCount int
		wantNames []string
	}{
		"successful get agents": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				// Handle GET requests to agents endpoint
				responseBody := `{
					"meta":{
						"limit":3,
						"offset":0,
						"total_count":3,
						"next":null,
						"previous":null
					},
					"objects":[
						{
							"name":"agent1",
							"uuid_url":"uuid1"
						},{
							"name":"agent2",
							"uuid_url":"uuid2"
						},{
							"name":"agent3",
							"uuid_url":"uuid3"
						}
					]
				}`
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, responseBody)
			},
			wantErr:   false,
			wantCount: 3,
			wantNames: []string{"agent1", "agent2", "agent3"},
		},
		"empty agents list": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				responseBody := `{
					"meta":{
						"limit":0,
						"offset":0,
						"total_count":0,
						"next":null,
						"previous":null
					},
					"objects":[]
				}`
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, responseBody)
			},
			wantErr:   false,
			wantCount: 0,
			wantNames: []string{},
		},
		"server error": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				errorResp := Error{
					Title:  "Internal Server Error",
					Detail: "Something went wrong",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:   true,
			wantCount: 0,
			wantNames: nil,
		},
		"not found error": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				errorResp := Error{
					Title:  "Not Found",
					Detail: "Resource not found",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:   true,
			wantCount: 0,
			wantNames: nil,
		},
		"unauthorized (401)": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				errorResp := Error{
					Type:   "unauthorized",
					Title:  "Unauthorized",
					Detail: "Authentication required",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:   true,
			wantCount: 0,
			wantNames: nil,
		},
		"forbidden (403)": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				errorResp := Error{
					Type:   "forbidden",
					Title:  "Forbidden",
					Detail: "Access denied",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:   true,
			wantCount: 0,
			wantNames: nil,
		},
		"bad request (400)": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				errorResp := Error{
					Type:   "bad.request",
					Title:  "Bad Request",
					Detail: "Invalid request parameters",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:   true,
			wantCount: 0,
			wantNames: nil,
		},
		"with contract ID": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))
				responseBody := struct {
					Meta    PaginationMeta `json:"meta"`
					Objects []Connector    `json:"objects"`
				}{
					Meta: PaginationMeta{
						Limit:      10,
						Next:       nil,
						Offset:     0,
						Previous:   nil,
						TotalCount: 2,
					},
					Objects: []Connector{
						{Name: "agent1", UUIDURL: "uuid1"},
						{Name: "agent2", UUIDURL: "uuid2"},
					},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr:   false,
			wantCount: 2,
			wantNames: []string{"agent1", "agent2"},
		},
		"with limit offset and contractId": {
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/agents", r.URL.Path)
				assert.Equal(t, "true", r.URL.Query().Get("expand"))
				assert.Equal(t, "25", r.URL.Query().Get("limit"))
				assert.Equal(t, "50", r.URL.Query().Get("offset"))
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))

				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, map[string]any{
					"meta":    PaginationMeta{Limit: 25, Offset: 50, TotalCount: 1},
					"objects": []Connector{{Name: "connector-a", UUIDURL: "uuid-a"}},
				})
			},
			params: &ListConnectorsRequest{
				Limit:      25,
				Offset:     50,
				ContractID: "ctr_123",
			},
			wantErr:   false,
			wantCount: 1,
			wantNames: []string{"connector-a"},
		},
		"with account switch key": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				responseBody := struct {
					Meta    PaginationMeta `json:"meta"`
					Objects []Connector    `json:"objects"`
				}{
					Meta: PaginationMeta{
						Limit:      10,
						Next:       nil,
						Offset:     0,
						Previous:   nil,
						TotalCount: 1,
					},
					Objects: []Connector{
						{Name: "agent1", UUIDURL: "uuid1"},
					},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr:   false,
			wantCount: 1,
			wantNames: []string{"agent1"},
		},
		"validation failure - negative limit": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
			params:    &ListConnectorsRequest{Limit: -1},
			wantErr:   true,
			wantCount: 0,
			withError: func(t *testing.T, err error) {
				requireRootError(t, err, ErrListConnectors)
				assert.Contains(t, err.Error(), "Limit")
			},
		},
		"validation failure - negative offset": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
			params:    &ListConnectorsRequest{Offset: -1},
			wantErr:   true,
			wantCount: 0,
			withError: func(t *testing.T, err error) {
				requireRootError(t, err, ErrListConnectors)
				assert.Contains(t, err.Error(), "Offset")
			},
		},
		"malformed JSON response": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, "invalid json{")
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				requireRootError(t, err, ErrListConnectors)
			},
			wantCount: 0,
			wantNames: nil,
		},
		"rate limit (429)": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusTooManyRequests)
				errorResp := Error{
					Type:   "rate.limit",
					Title:  "Too Many Requests",
					Detail: "Rate limit exceeded",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:   true,
			wantCount: 0,
			wantNames: nil,
		},
		"unprocessable entity (422)": {
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnprocessableEntity)
				errorResp := Error{
					Type:   "unprocessable.entity",
					Title:  "Unprocessable Entity",
					Detail: "Invalid request format",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:   true,
			wantCount: 0,
			wantNames: nil,
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, tt.handler)
			defer server.Close()

			var params ListConnectorsRequest
			if tt.params != nil {
				params = *tt.params
			} else {
				// Set contract ID if test name indicates it
				if strings.Contains(testName, "contract ID") {
					params.ContractID = "ctr_123"
				}
			}

			resp, err := client.ListConnectors(context.Background(), params)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, resp)
				if tt.withError != nil {
					tt.withError(t, err)
				}
			} else {
				assert.NoError(t, err)
				require.NotNil(t, resp)
				if tt.wantCount == 0 {
					assert.Empty(t, resp.Connectors)
				} else {
					assert.Equal(t, tt.wantCount, len(resp.Connectors))
					for i, name := range tt.wantNames {
						if i < len(resp.Connectors) {
							assert.Equal(t, name, resp.Connectors[i].Name)
						}
					}
				}
			}
		})
	}
}

func TestDeleteConnector(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		uuidURL    string
		contractID string
		accountKey string
		handler    http.HandlerFunc
		wantErr    bool
		withError  func(*testing.T, error)
	}{
		"successful delete with NoContent status": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Contains(t, r.URL.Path, "/test-uuid")
				w.WriteHeader(http.StatusNoContent)
			},
			wantErr: false,
		},
		"delete with OK status returns error": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Contains(t, r.URL.Path, "/test-uuid")
				w.WriteHeader(http.StatusOK)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, ErrDeleteConnector.Error())
			},
		},
		"connector not found": {
			uuidURL: "non-existent",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				errorResp := Error{
					Title:  "Not Found",
					Detail: "Connector not found",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Not Found")
			},
		},
		"unauthorized": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				errorResp := Error{
					Title:  "Unauthorized",
					Detail: "Authentication required",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Unauthorized")
			},
		},
		"forbidden": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				errorResp := Error{
					Title:  "Forbidden",
					Detail: "Access denied",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Forbidden")
			},
		},
		"bad request": {
			uuidURL: "invalid-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				errorResp := Error{
					Title:  "Bad Request",
					Detail: "Invalid connector UUID",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Bad Request")
			},
		},
		"conflict - connector in use": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusConflict)
				errorResp := Error{
					Title:  "Conflict",
					Detail: "Connector is currently in use",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Conflict")
			},
		},
		"unprocessable entity": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnprocessableEntity)
				errorResp := Error{
					Title:  "Unprocessable Entity",
					Detail: "Validation failed",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Unprocessable Entity")
			},
		},
		"rate limit": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusTooManyRequests)
				errorResp := Error{
					Title:  "Too Many Requests",
					Detail: "Rate limit exceeded",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Too Many Requests")
			},
		},
		"server error": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				errorResp := Error{
					Title:  "Internal Server Error",
					Detail: "Something went wrong",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Internal Server Error")
			},
		},
		"with contract ID": {
			uuidURL:    "test-uuid",
			contractID: "test-contract",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Equal(t, "test-contract", r.URL.Query().Get("contractId"))
				w.WriteHeader(http.StatusNoContent)
			},
			wantErr: false,
		},
		"with account switch key": {
			uuidURL:    "test-uuid",
			accountKey: "test-account",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				w.WriteHeader(http.StatusNoContent)
			},
			wantErr: false,
		},
		"with contract ID and account switch key": {
			uuidURL:    "test-uuid",
			contractID: "test-contract",
			accountKey: "test-account",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Equal(t, "test-contract", r.URL.Query().Get("contractId"))
				w.WriteHeader(http.StatusNoContent)
			},
			wantErr: false,
		},
		"empty UUID validation": {
			uuidURL: "",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrDeleteConnector, "ConnectorUUIDURL")
			},
		},
		"verify correct URL path": {
			uuidURL: "connector-123",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodDelete, r.Method)
				assert.Contains(t, r.URL.Path, "connector-123")
				w.WriteHeader(http.StatusNoContent)
			},
			wantErr: false,
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, tt.handler)
			defer server.Close()

			params := DeleteConnectorRequest{
				ConnectorUUIDURL: tt.uuidURL,
				ContractID:       tt.contractID,
			}
			err := client.DeleteConnector(context.Background(), params)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.withError != nil {
					tt.withError(t, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestAssignAgents(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          AssignAgentsRequest
		responseStatus   int
		responseBody     string
		expectedResponse AssignAgentsResponse
		expectedError    error
		validationField  string
	}{
		"201 Created": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}, {UUIDURL: "uuid-2"}}},
			},
			responseStatus: http.StatusCreated,
			responseBody: `[{"agent":{"uuid_url":"uuid-1"},"resource_uri":{"href":"/api/v1/agents/uuid-1"}},
				{"agent":{"uuid_url":"uuid-2"},"resource_uri":{"href":"/api/v1/agents/uuid-2"}}]`,
			expectedResponse: AssignAgentsResponse{
				{Agent: AppAgent{UUIDURL: "uuid-1"}, ResourceURI: AppAgentResourceURI{Href: "/api/v1/agents/uuid-1"}},
				{Agent: AppAgent{UUIDURL: "uuid-2"}, ResourceURI: AppAgentResourceURI{Href: "/api/v1/agents/uuid-2"}},
			},
		},
		"201 Created with contract ID": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
				ContractID: "ctr_123",
			},
			responseStatus: http.StatusCreated,
			responseBody:   `[{"agent":{"uuid_url":"uuid-1"},"resource_uri":{"href":"/api/v1/agents/uuid-1"}}]`,
			expectedResponse: AssignAgentsResponse{
				{Agent: AppAgent{UUIDURL: "uuid-1"}, ResourceURI: AppAgentResourceURI{Href: "/api/v1/agents/uuid-1"}},
			},
		},
		"200 OK": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			responseStatus: http.StatusOK,
			responseBody:   `[{"agent":{"uuid_url":"uuid-1"},"resource_uri":{"href":"/api/v1/agents/uuid-1"}}]`,
			expectedResponse: AssignAgentsResponse{
				{Agent: AppAgent{UUIDURL: "uuid-1"}, ResourceURI: AppAgentResourceURI{Href: "/api/v1/agents/uuid-1"}},
			},
		},
		"single object instead of a list": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			responseStatus: http.StatusCreated,
			responseBody:   `{"agent":{"uuid_url":"uuid-1"}}`,
			expectedError:  ErrAssignAgents,
		},
		"201 malformed JSON": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			responseStatus: http.StatusCreated,
			responseBody:   `[{"agent":`,
			expectedError:  ErrAssignAgents,
		},
		"validation failure - missing AppUUIDURL": {
			request: AssignAgentsRequest{
				Body: AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			expectedError:   ErrAssignAgents,
			validationField: "AppUUIDURL",
		},
		"validation failure - empty Agents": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{}},
			},
			expectedError:   ErrAssignAgents,
			validationField: "Body.Agents",
		},
		"400 bad request": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"bad.request","title":"Bad Request","detail":"Invalid agent assignment"}`,
			expectedError:  ErrAssignAgents,
		},
		"403 forbidden": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			responseStatus: http.StatusForbidden,
			responseBody:   `{"type":"forbidden","title":"Forbidden","detail":"Access denied"}`,
			expectedError:  ErrAssignAgents,
		},
		"404 not found": {
			request: AssignAgentsRequest{
				AppUUIDURL: "non-existent-app",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			responseStatus: http.StatusNotFound,
			responseBody:   `{"type":"not.found","title":"Not Found","detail":"Application not found"}`,
			expectedError:  ErrAssignAgents,
		},
		"500 internal server error": {
			request: AssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       AssignAgentsBody{Agents: []AgentUUIDURL{{UUIDURL: "uuid-1"}}},
			},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"Failed to assign agents"}`,
			expectedError:  ErrAssignAgents,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+test.request.AppUUIDURL+"/agents", r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")

				var requestBody AssignAgentsBody
				mustDecodeJSONBody(t, r, &requestBody)
				assert.Equal(t, test.request.Body, requestBody)

				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.AssignAgents(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

// TestGetConnector tests GetConnector with various scenarios
func TestGetConnector(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		uuidURL      string
		contractID   string
		accountKey   string
		handler      http.HandlerFunc
		wantErr      bool
		withError    func(*testing.T, error)
		validateConn func(*testing.T, *GetConnectorResponse)
	}{
		"successful get connector": {
			uuidURL: "test-connector-uuid",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Contains(t, r.URL.Path, "test-connector-uuid")

				connector := Connector{
					UUIDURL:               "test-connector-uuid",
					Name:                  "Test Connector",
					Description:           ptr.To("Test description"),
					Status:                1,
					Package:               1,
					DebugChannelPermitted: true,
					AdvancedSettings: ConnAdvancedSettings{
						NetworkInfo: []string{"0.0.0.0/0"},
					},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, connector)
			},
			wantErr: false,
			validateConn: func(t *testing.T, c *GetConnectorResponse) {
				assert.Equal(t, "test-connector-uuid", c.UUIDURL)
				assert.Equal(t, "Test Connector", c.Name)
				assert.NotNil(t, c.Description)
				assert.Equal(t, "Test description", *c.Description)
			},
		},
		"200 OK with all fields": {
			uuidURL: "all-fields-uuid",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				connector := Connector{
					Name:                  "Full Connector",
					ActivationCode:        ptr.To("act-code-123"),
					AdvancedSettings:      ConnAdvancedSettings{NetworkInfo: []string{"10.0.0.0/8", "192.168.0.0/16"}},
					AgentInfraType:        1,
					AgentType:             2,
					AgentUpgradeEnabled:   true,
					AgentUpgradeSuspended: false,
					AgentVersion:          ptr.To("4.7.0"),
					CPU:                   ptr.To("Intel Xeon E5-2686"),
					DataService:           true,
					DebugChannelPermitted: true,
					Description:           ptr.To("Full connector with all fields"),
					DHCP:                  "static",
					DiskSize:              ptr.To("100GB"),
					DownloadURL:           ptr.To("https://download.example.com/connector"),
					Gateway:               ptr.To("10.0.0.1"),
					GeoLocation:           ptr.To("US-East"),
					Hostname:              ptr.To("connector1.internal.com"),
					IPAddr:                ptr.To("10.0.1.100"),
					LastCheckin:           ptr.To(Timestamp{time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC)}),
					LoadStatus:            ptr.To("normal"),
					MAC:                   ptr.To("00:1A:2B:3C:4D:5E"),
					ManualOverride:        true,
					OSUpgradesUpToDate:    true,
					OSVersion:             ptr.To("Ubuntu 22.04"),
					Package:               1,
					Policy:                "default",
					PrivateIP:             ptr.To("10.0.1.100"),
					PublicIP:              ptr.To("203.0.113.50"),
					RAMSize:               ptr.To("16GB"),
					Reach:                 1,
					Region:                ptr.To("us-east-1"),
					State:                 1,
					Status:                1,
					Subnet:                ptr.To("10.0.1.0/24"),
					Timezone:              ptr.To("America/New_York"),
					UnificationStatus:     1,
					UpAppsCount:           5,
					UpDirCount:            2,
					UUID:                  "raw-uuid-123",
					UUIDURL:               "all-fields-uuid",
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, connector)
			},
			wantErr: false,
			validateConn: func(t *testing.T, c *GetConnectorResponse) {
				assert.Equal(t, "all-fields-uuid", c.UUIDURL)
				assert.Equal(t, "Full Connector", c.Name)
				assert.Equal(t, ptr.To("act-code-123"), c.ActivationCode)
				assert.Equal(t, []string{"10.0.0.0/8", "192.168.0.0/16"}, c.AdvancedSettings.NetworkInfo)
				assert.Equal(t, int64(1), c.AgentInfraType)
				assert.Equal(t, int64(2), c.AgentType)
				assert.True(t, c.AgentUpgradeEnabled)
				assert.False(t, c.AgentUpgradeSuspended)
				assert.Equal(t, ptr.To("4.7.0"), c.AgentVersion)
				assert.Equal(t, ptr.To("Intel Xeon E5-2686"), c.CPU)
				assert.True(t, c.DataService)
				assert.True(t, c.DebugChannelPermitted)
				assert.Equal(t, ptr.To("Full connector with all fields"), c.Description)
				assert.Equal(t, "static", c.DHCP)
				assert.Equal(t, ptr.To("100GB"), c.DiskSize)
				assert.Equal(t, ptr.To("https://download.example.com/connector"), c.DownloadURL)
				assert.Equal(t, ptr.To("10.0.0.1"), c.Gateway)
				assert.Equal(t, ptr.To("US-East"), c.GeoLocation)
				assert.Equal(t, ptr.To("connector1.internal.com"), c.Hostname)
				assert.Equal(t, ptr.To("10.0.1.100"), c.IPAddr)
				assert.Equal(t, Timestamp{time.Date(2024, 6, 15, 10, 30, 0, 0, time.UTC)}, *c.LastCheckin)
				assert.Equal(t, ptr.To("normal"), c.LoadStatus)
				assert.Equal(t, ptr.To("00:1A:2B:3C:4D:5E"), c.MAC)
				assert.True(t, c.ManualOverride)
				assert.True(t, c.OSUpgradesUpToDate)
				assert.Equal(t, ptr.To("Ubuntu 22.04"), c.OSVersion)
				assert.Equal(t, int64(1), c.Package)
				assert.Equal(t, "default", c.Policy)
				assert.Equal(t, ptr.To("10.0.1.100"), c.PrivateIP)
				assert.Equal(t, ptr.To("203.0.113.50"), c.PublicIP)
				assert.Equal(t, ptr.To("16GB"), c.RAMSize)
				assert.Equal(t, int64(1), c.Reach)
				assert.Equal(t, ptr.To("us-east-1"), c.Region)
				assert.Equal(t, int64(1), c.State)
				assert.Equal(t, int64(1), c.Status)
				assert.Equal(t, ptr.To("10.0.1.0/24"), c.Subnet)
				assert.Equal(t, ptr.To("America/New_York"), c.Timezone)
				assert.Equal(t, int64(1), c.UnificationStatus)
				assert.Equal(t, int64(5), c.UpAppsCount)
				assert.Equal(t, int64(2), c.UpDirCount)
				assert.Equal(t, "raw-uuid-123", c.UUID)
			},
		},
		"connector not found (404)": {
			uuidURL: "non-existent-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				errorResp := Error{
					Type:   "not.found",
					Title:  "Not Found",
					Detail: "Connector not found",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Not Found")
			},
		},
		"server error (500)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				errorResp := Error{
					Type:   "internal.server.error",
					Title:  "Internal Server Error",
					Detail: "Something went wrong",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Internal Server Error")
			},
		},
		"unauthorized (401)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				errorResp := Error{
					Type:   "unauthorized",
					Title:  "Unauthorized",
					Detail: "Authentication required",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Unauthorized")
			},
		},
		"forbidden (403)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				errorResp := Error{
					Type:   "forbidden",
					Title:  "Forbidden",
					Detail: "Access denied",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Forbidden")
			},
		},
		"bad request (400)": {
			uuidURL: "invalid-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				errorResp := Error{
					Type:   "bad.request",
					Title:  "Bad Request",
					Detail: "Invalid connector UUID",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Bad Request")
			},
		},
		"with contract ID": {
			uuidURL:    "test-uuid",
			contractID: "ctr_123",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))
				connector := Connector{
					UUIDURL: "test-uuid",
					Name:    "Test Connector",
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, connector)
			},
			wantErr: false,
		},
		"with account switch key": {
			uuidURL:    "test-uuid",
			accountKey: "acc_123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				connector := Connector{
					UUIDURL: "test-uuid",
					Name:    "Test Connector",
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, connector)
			},
			wantErr: false,
		},
		"malformed JSON response": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, "invalid json{")
			},
			wantErr: true,
		},
		"empty response body": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				// Empty body will cause JSON decode error
				mustWriteString(t, w, "")
			},
			wantErr: true, // Empty body causes JSON decode error
		},
		"connector with null description": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				connector := Connector{
					UUIDURL:     "test-uuid",
					Name:        "Test Connector",
					Description: nil,
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, connector)
			},
			wantErr: false,
			validateConn: func(t *testing.T, c *GetConnectorResponse) {
				assert.Nil(t, c.Description)
			},
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, tt.handler)
			defer server.Close()

			params := GetConnectorRequest{
				ConnectorUUIDURL: tt.uuidURL,
				ContractID:       tt.contractID,
			}
			connector, err := client.GetConnector(context.Background(), params)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.withError != nil {
					tt.withError(t, err)
				}
				assert.Nil(t, connector)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, connector)
				if tt.validateConn != nil {
					tt.validateConn(t, connector)
				}
			}
		})
	}
}

// TestGetConnector_Validation tests validation errors
func TestGetConnector_Validation(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		params    GetConnectorRequest
		wantErr   bool
		withError func(*testing.T, error)
	}{
		"empty UUID URL": {
			params: GetConnectorRequest{
				ConnectorUUIDURL: "",
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrGetConnector, "ConnectorUUIDURL")
			},
		},
		"valid UUID URL": {
			params: GetConnectorRequest{
				ConnectorUUIDURL: "valid-uuid",
			},
			wantErr: false,
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {})
			defer server.Close()

			_, err := client.GetConnector(context.Background(), tt.params)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.withError != nil {
					tt.withError(t, err)
				}
			}
		})
	}
}

// TestApproveConnector tests ApproveConnector with various scenarios
func TestApproveConnector(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		uuidURL    string
		contractID string
		accountKey string
		handler    http.HandlerFunc
		wantErr    bool
		withError  func(*testing.T, error)
	}{
		"successful approve with OK status": {
			uuidURL: "test-connector-uuid",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Contains(t, r.URL.Path, "test-connector-uuid")
				assert.Contains(t, r.URL.Path, "approve")
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")
				var body map[string]interface{}
				mustDecodeJSONBody(t, r, &body)
				assert.Empty(t, body)
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, `{"message":"approved"}`)
			},
			wantErr: false,
		},
		"connector not found (404)": {
			uuidURL: "non-existent-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				errorResp := Error{
					Type:   "not.found",
					Title:  "Not Found",
					Detail: "Connector not found",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Not Found")
			},
		},
		"server error (500)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				errorResp := Error{
					Type:   "internal.server.error",
					Title:  "Internal Server Error",
					Detail: "Something went wrong",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Internal Server Error")
			},
		},
		"bad request (400)": {
			uuidURL: "invalid-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				errorResp := Error{
					Type:   "bad.request",
					Title:  "Bad Request",
					Detail: "Invalid connector UUID or already approved",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Bad Request")
			},
		},
		"unauthorized (401)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				errorResp := Error{
					Type:   "unauthorized",
					Title:  "Unauthorized",
					Detail: "Authentication required",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Unauthorized")
			},
		},
		"forbidden (403)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				errorResp := Error{
					Type:   "forbidden",
					Title:  "Forbidden",
					Detail: "Access denied",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Forbidden")
			},
		},
		"approve with created status returns error": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Contains(t, r.URL.Path, "approve")
				w.WriteHeader(http.StatusCreated)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				requireRootError(t, err, ErrApproveConnector)
			},
		},
		"with contract ID": {
			uuidURL:    "test-uuid",
			contractID: "ctr_123",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, `{"message":"approved"}`)
			},
			wantErr: false,
		},
		"with account switch key": {
			uuidURL:    "test-uuid",
			accountKey: "acc_123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, `{"message":"approved"}`)
			},
			wantErr: false,
		},
		"unprocessable entity (422)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnprocessableEntity)
				errorResp := Error{
					Type:   "unprocessable.entity",
					Title:  "Unprocessable Entity",
					Detail: "Connector cannot be approved in current state",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Unprocessable Entity")
			},
		},
		"rate limit (429)": {
			uuidURL: "test-uuid",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusTooManyRequests)
				errorResp := Error{
					Type:   "rate.limit",
					Title:  "Too Many Requests",
					Detail: "Rate limit exceeded",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorContains(t, err, "Too Many Requests")
			},
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, tt.handler)
			defer server.Close()

			params := ApproveConnectorRequest{
				ConnectorUUIDURL: tt.uuidURL,
				ContractID:       tt.contractID,
			}
			_, err := client.ApproveConnector(context.Background(), params)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.withError != nil {
					tt.withError(t, err)
				}
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

// TestApproveConnector_Validation tests validation errors
func TestApproveConnector_Validation(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		params    ApproveConnectorRequest
		wantErr   bool
		withError func(*testing.T, error)
	}{
		"empty UUID URL": {
			params: ApproveConnectorRequest{
				ConnectorUUIDURL: "",
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrApproveConnector, "ConnectorUUIDURL")
			},
		},
		"valid UUID URL": {
			params: ApproveConnectorRequest{
				ConnectorUUIDURL: "valid-uuid",
			},
			wantErr: false,
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {})
			defer server.Close()

			_, err := client.ApproveConnector(context.Background(), tt.params)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.withError != nil {
					tt.withError(t, err)
				}
			}
		})
	}
}

func TestGetAppAgents(t *testing.T) {
	t.Parallel()
	makeAppAgent := func(name, uuid string) AppAgentObject {
		return AppAgentObject{
			Agent: AppAgent{
				Name:    name,
				UUIDURL: uuid,
			},
		}
	}

	tests := map[string]struct {
		appUUIDURL     string
		contractID     string
		limit          int64
		offset         int64
		expectedLimit  string
		expectedOffset string
		handler        http.HandlerFunc
		wantErr        bool
		wantResp       *ListAppAgentsResponse
	}{
		"successful get app agents": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				responseBody := ListAppAgentsResponse{
					Agents: []AppAgentObject{makeAppAgent("agent1", "uuid1"), makeAppAgent("agent2", "uuid2")},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr: false,
			wantResp: &ListAppAgentsResponse{
				Agents: []AppAgentObject{makeAppAgent("agent1", "uuid1"), makeAppAgent("agent2", "uuid2")},
			},
		},
		"with limit, offset and contract ID": {
			appUUIDURL:     "app-123",
			contractID:     "ctr_123",
			limit:          1000,
			offset:         2000,
			expectedLimit:  "1000",
			expectedOffset: "2000",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, http.MethodGet, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/app-123/agents", r.URL.Path)
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))
				responseBody := ListAppAgentsResponse{
					Meta:   PaginationMeta{Limit: 1000, Offset: 2000, TotalCount: 2001, Previous: ptr.To("/crux/v1/mgmt-pop/apps/app-123/agents?limit=1000&offset=1000")},
					Agents: []AppAgentObject{makeAppAgent("agent2001", "uuid2001")},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantResp: &ListAppAgentsResponse{
				Meta:   PaginationMeta{Limit: 1000, Offset: 2000, TotalCount: 2001, Previous: ptr.To("/crux/v1/mgmt-pop/apps/app-123/agents?limit=1000&offset=1000")},
				Agents: []AppAgentObject{makeAppAgent("agent2001", "uuid2001")},
			},
		},
		"empty agents list": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				responseBody := ListAppAgentsResponse{
					Agents: []AppAgentObject{},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr: false,
			wantResp: &ListAppAgentsResponse{
				Agents: []AppAgentObject{},
			},
		},
		"server error": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusInternalServerError)
				errorResp := Error{
					Title:  "Internal Server Error",
					Detail: "Something went wrong",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:  true,
			wantResp: nil,
		},
		"application not found (404)": {
			appUUIDURL: "non-existent-app",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusNotFound)
				errorResp := Error{
					Type:   "not.found",
					Title:  "Not Found",
					Detail: "Application not found",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:  true,
			wantResp: nil,
		},
		"unauthorized (401)": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnauthorized)
				errorResp := Error{
					Type:   "unauthorized",
					Title:  "Unauthorized",
					Detail: "Authentication required",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:  true,
			wantResp: nil,
		},
		"forbidden (403)": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusForbidden)
				errorResp := Error{
					Type:   "forbidden",
					Title:  "Forbidden",
					Detail: "Access denied",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:  true,
			wantResp: nil,
		},
		"bad request (400)": {
			appUUIDURL: "invalid-app-id",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusBadRequest)
				errorResp := Error{
					Type:   "bad.request",
					Title:  "Bad Request",
					Detail: "Invalid application UUID",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:  true,
			wantResp: nil,
		},
		"with contract ID": {
			appUUIDURL: "app-123",
			contractID: "ctr_123",
			handler: func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "ctr_123", r.URL.Query().Get("contractId"))
				responseBody := ListAppAgentsResponse{
					Agents: []AppAgentObject{makeAppAgent("agent1", "uuid1")},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr: false,
			wantResp: &ListAppAgentsResponse{
				Agents: []AppAgentObject{makeAppAgent("agent1", "uuid1")},
			},
		},
		"with account switch key": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				responseBody := ListAppAgentsResponse{
					Agents: []AppAgentObject{makeAppAgent("agent1", "uuid1")},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr: false,
			wantResp: &ListAppAgentsResponse{
				Agents: []AppAgentObject{makeAppAgent("agent1", "uuid1")},
			},
		},
		"agents returned in API order": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				responseBody := ListAppAgentsResponse{
					Agents: []AppAgentObject{makeAppAgent("zebra", "uuid3"), makeAppAgent("alpha", "uuid1"), makeAppAgent("beta", "uuid2")},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr: false,
			wantResp: &ListAppAgentsResponse{
				Agents: []AppAgentObject{makeAppAgent("zebra", "uuid3"), makeAppAgent("alpha", "uuid1"), makeAppAgent("beta", "uuid2")},
			},
		},
		"malformed JSON response": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusOK)
				mustWriteString(t, w, "invalid json{")
			},
			wantErr:  true,
			wantResp: nil,
		},
		"rate limit (429)": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusTooManyRequests)
				errorResp := Error{
					Type:   "rate.limit",
					Title:  "Too Many Requests",
					Detail: "Rate limit exceeded",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:  true,
			wantResp: nil,
		},
		"unprocessable entity (422)": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(http.StatusUnprocessableEntity)
				errorResp := Error{
					Type:   "unprocessable.entity",
					Title:  "Unprocessable Entity",
					Detail: "Invalid request format",
				}
				mustEncodeJSON(t, w, errorResp)
			},
			wantErr:  true,
			wantResp: nil,
		},
		"single agent": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				responseBody := ListAppAgentsResponse{
					Agents: []AppAgentObject{makeAppAgent("single-agent", "uuid1")},
				}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr: false,
			wantResp: &ListAppAgentsResponse{
				Agents: []AppAgentObject{makeAppAgent("single-agent", "uuid1")},
			},
		},
		"large number of agents": {
			appUUIDURL: "app-123",
			handler: func(w http.ResponseWriter, _ *http.Request) {
				agents := make([]AppAgentObject, 10)
				for i := 0; i < 10; i++ {
					agents[i] = makeAppAgent(fmt.Sprintf("agent%d", i+1), fmt.Sprintf("uuid%d", i+1))
				}
				responseBody := ListAppAgentsResponse{Agents: agents}
				w.WriteHeader(http.StatusOK)
				mustEncodeJSON(t, w, responseBody)
			},
			wantErr: false,
			wantResp: func() *ListAppAgentsResponse {
				agents := make([]AppAgentObject, 10)
				for i := 0; i < 10; i++ {
					agents[i] = makeAppAgent(fmt.Sprintf("agent%d", i+1), fmt.Sprintf("uuid%d", i+1))
				}
				return &ListAppAgentsResponse{Agents: agents}
			}(),
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, tt.expectedLimit, r.URL.Query().Get("limit"))
				assert.Equal(t, tt.expectedOffset, r.URL.Query().Get("offset"))
				tt.handler(w, r)
			})
			defer server.Close()

			params := ListAppAgentsRequest{
				AppUUIDURL: tt.appUUIDURL,
				ContractID: tt.contractID,
				Limit:      tt.limit,
				Offset:     tt.offset,
			}

			result, err := client.ListAppAgents(context.Background(), params)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Nil(t, result)
			} else {
				assert.NoError(t, err)
				assert.Equal(t, tt.wantResp, result)
			}
		})
	}
}

// TestGetAppAgents_Validation tests validation errors.
func TestGetAppAgents_Validation(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		params    ListAppAgentsRequest
		wantErr   bool
		withError func(*testing.T, error)
	}{
		"empty UUID URL": {
			params: ListAppAgentsRequest{
				AppUUIDURL: "",
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				assert.ErrorIs(t, err, ErrListAppAgents)
				assert.ErrorIs(t, err, ErrStructValidation)
				assert.Contains(t, err.Error(), "AppUUIDURL")
			},
		},
		"negative limit": {
			params: ListAppAgentsRequest{
				AppUUIDURL: "valid-app-uuid",
				Limit:      -1,
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrListAppAgents, "Limit: must be no less than 0")
			},
		},
		"negative offset": {
			params: ListAppAgentsRequest{
				AppUUIDURL: "valid-app-uuid",
				Offset:     -1,
			},
			wantErr: true,
			withError: func(t *testing.T, err error) {
				requireValidationError(t, err, ErrListAppAgents, "Offset: must be no less than 0")
			},
		},
		"valid app UUID URL": {
			params: ListAppAgentsRequest{
				AppUUIDURL: "valid-app-uuid",
			},
			wantErr: false,
		},
	}

	for testName, tt := range tests {
		t.Run(testName, func(t *testing.T) {
			t.Parallel()
			client, server := mockAPIClient(t, func(_ http.ResponseWriter, _ *http.Request) {})
			defer server.Close()

			_, err := client.ListAppAgents(context.Background(), tt.params)
			if tt.wantErr {
				assert.Error(t, err)
				if tt.withError != nil {
					tt.withError(t, err)
				}
			}
		})
	}
}

func TestUnAssignAgents(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request         UnAssignAgentsRequest
		responseStatus  int
		responseBody    string
		expectedError   error
		validationField string
	}{
		"204 no content": {
			request: UnAssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       UnAssignAgentsBody{Agents: []string{"uuid-1", "uuid-2"}},
			},
			responseStatus: http.StatusNoContent,
		},
		"204 no content with contract ID": {
			request: UnAssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       UnAssignAgentsBody{Agents: []string{"uuid-1"}},
				ContractID: "ctr_123",
			},
			responseStatus: http.StatusNoContent,
		},
		"validation failure - missing AppUUIDURL": {
			request: UnAssignAgentsRequest{
				Body: UnAssignAgentsBody{Agents: []string{"uuid-1"}},
			},
			expectedError:   ErrUnAssignAgents,
			validationField: "AppUUIDURL",
		},
		"validation failure - empty Body.Agents": {
			request: UnAssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       UnAssignAgentsBody{Agents: []string{}},
			},
			expectedError:   ErrUnAssignAgents,
			validationField: "Body.Agents",
		},
		"400 bad request": {
			request: UnAssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       UnAssignAgentsBody{Agents: []string{"uuid-1"}},
			},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"bad.request","title":"Bad Request","detail":"Invalid agent unassignment"}`,
			expectedError:  ErrUnAssignAgents,
		},
		"403 forbidden": {
			request: UnAssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       UnAssignAgentsBody{Agents: []string{"uuid-1"}},
			},
			responseStatus: http.StatusForbidden,
			responseBody:   `{"type":"forbidden","title":"Forbidden","detail":"Access denied"}`,
			expectedError:  ErrUnAssignAgents,
		},
		"404 not found": {
			request: UnAssignAgentsRequest{
				AppUUIDURL: "non-existent-app",
				Body:       UnAssignAgentsBody{Agents: []string{"uuid-1"}},
			},
			responseStatus: http.StatusNotFound,
			responseBody:   `{"type":"not.found","title":"Not Found","detail":"Application not found"}`,
			expectedError:  ErrUnAssignAgents,
		},
		"500 internal server error": {
			request: UnAssignAgentsRequest{
				AppUUIDURL: "app-123",
				Body:       UnAssignAgentsBody{Agents: []string{"uuid-1"}},
			},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"Failed to unassign agents"}`,
			expectedError:  ErrUnAssignAgents,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/apps/"+test.request.AppUUIDURL+"/agents", r.URL.Path)
				assert.Equal(t, "delete", r.URL.Query().Get("method"))
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")

				var requestBody UnAssignAgentsBody
				mustDecodeJSONBody(t, r, &requestBody)
				assert.Equal(t, test.request.Body.Agents, requestBody.Agents)

				w.WriteHeader(test.responseStatus)
				if test.responseBody != "" {
					mustWriteString(t, w, test.responseBody)
				}
			})
			defer server.Close()

			err := client.UnAssignAgents(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				return
			}

			require.NoError(t, err)
		})
	}
}

// TestUpdateConnector_Comprehensive tests UpdateConnector with comprehensive scenarios
func TestUpdateConnector(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          UpdateConnectorRequest
		responseStatus   int
		responseBody     string
		expectedResponse *UpdateConnectorResponse
		expectedError    error
		validationField  string
	}{
		"200 OK": {
			request: UpdateConnectorRequest{
				ConnectorUUIDURL: "test-uuid-123",
				ContractID:       "ctr_123",
				Body: UpdateConnectorBody{
					UUIDURL:               "test-uuid-123",
					Name:                  "updated-connector",
					Description:           ptr.To("Updated description"),
					DebugChannelPermitted: true,
					Package:               3,
				},
			},
			responseStatus: http.StatusOK,
			responseBody:   `{"uuid_url":"test-uuid-123","name":"updated-connector","debug_channel_permitted":true}`,
			expectedResponse: &UpdateConnectorResponse{
				UUIDURL:               "test-uuid-123",
				Name:                  "updated-connector",
				DebugChannelPermitted: true,
			},
		},
		"200 malformed JSON": {
			request: UpdateConnectorRequest{
				ConnectorUUIDURL: "test-uuid-123",
				Body: UpdateConnectorBody{
					Name:    "updated-connector",
					Package: 3,
				},
			},
			responseStatus: http.StatusOK,
			responseBody:   `{"uuid_url":`,
			expectedError:  ErrUpdateConnector,
		},
		"validation failure - missing ConnectorUUIDURL": {
			request:         UpdateConnectorRequest{},
			expectedError:   ErrUpdateConnector,
			validationField: "ConnectorUUIDURL",
		},
		"validation failure - missing body Name": {
			request: UpdateConnectorRequest{
				ConnectorUUIDURL: "test-uuid-123",
			},
			expectedError:   ErrUpdateConnector,
			validationField: "Name",
		},
		"validation failure - missing body Package": {
			request: UpdateConnectorRequest{
				ConnectorUUIDURL: "test-uuid-123",
				Body: UpdateConnectorBody{
					Name: "updated-connector",
				},
			},
			expectedError:   ErrUpdateConnector,
			validationField: "Package",
		},
		"400 bad request": {
			request: UpdateConnectorRequest{
				ConnectorUUIDURL: "bad-uuid",
				Body: UpdateConnectorBody{
					Name:    "updated-connector",
					Package: 3,
				},
			},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"validation_error","title":"Bad Request","detail":"invalid connector payload"}`,
			expectedError:  ErrUpdateConnector,
		},
		"500 internal server error": {
			request: UpdateConnectorRequest{
				ConnectorUUIDURL: "error-uuid",
				Body: UpdateConnectorBody{
					Name:    "updated-connector",
					Package: 3,
				},
			},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"backend failure"}`,
			expectedError:  ErrUpdateConnector,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPut, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/agents/"+test.request.ConnectorUUIDURL, r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")

				var requestBody UpdateConnectorBody
				mustDecodeJSONBody(t, r, &requestBody)
				assert.Equal(t, test.request.Body, requestBody)

				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.UpdateConnector(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}

func TestCreateConnector(t *testing.T) {
	t.Parallel()
	tests := map[string]struct {
		request          CreateConnectorRequest
		responseStatus   int
		responseBody     string
		expectedResponse *CreateConnectorResponse
		expectedError    error
		validationField  string
	}{
		"200 OK": {
			request: CreateConnectorRequest{
				ContractID: "ctr_123",
				Body: CreateConnectorBody{
					Name:                  "new-connector",
					Package:               1,
					Description:           ptr.To("Test connector"),
					DebugChannelPermitted: true,
				},
			},
			responseStatus: http.StatusOK,
			responseBody:   `{"uuid_url":"new-uuid-123","name":"new-connector","package":1,"debug_channel_permitted":true}`,
			expectedResponse: &CreateConnectorResponse{
				UUIDURL:               "new-uuid-123",
				Name:                  "new-connector",
				Package:               1,
				DebugChannelPermitted: true,
			},
		},
		"200 OK with all fields": {
			request: CreateConnectorRequest{
				ContractID: "ctr_456",
				Body: CreateConnectorBody{
					Name:                  "full-connector",
					Description:           ptr.To("Connector with all fields"),
					Status:                1,
					AdvancedSettings:      ConnAdvancedSettings{NetworkInfo: []string{"10.0.0.0/8"}},
					AuthService:           true,
					DataService:           true,
					DebugChannelPermitted: true,
					Package:               2,
				},
			},
			responseStatus: http.StatusOK,
			responseBody:   `{"uuid_url":"full-uuid-456","name":"full-connector","package":2,"debug_channel_permitted":true,"status":1,"auth_service":true,"data_service":true,"advanced_settings":{"network_info":["10.0.0.0/8"]}}`,
			expectedResponse: &CreateConnectorResponse{
				UUIDURL:               "full-uuid-456",
				Name:                  "full-connector",
				Package:               2,
				DebugChannelPermitted: true,
				Status:                1,
				DataService:           true,
				AdvancedSettings:      ConnAdvancedSettings{NetworkInfo: []string{"10.0.0.0/8"}},
			},
		},
		"200 malformed JSON": {
			request: CreateConnectorRequest{
				Body: CreateConnectorBody{
					Name:    "broken-connector",
					Package: 1,
				},
			},
			responseStatus: http.StatusOK,
			responseBody:   `{"uuid_url":`,
			expectedError:  ErrCreateConnector,
		},
		"validation failure": {
			request:         CreateConnectorRequest{},
			expectedError:   ErrCreateConnector,
			validationField: "Body",
		},
		"advanced settings validation": {
			request: CreateConnectorRequest{
				Body: CreateConnectorBody{
					Name:    "new-connector",
					Package: 1,
					AdvancedSettings: ConnAdvancedSettings{
						NetworkInfo: []string{""},
					},
				},
			},
			expectedError:   ErrCreateConnector,
			validationField: "AdvancedSettings",
		},
		"400 bad request": {
			request: CreateConnectorRequest{
				Body: CreateConnectorBody{
					Name:    "bad-connector",
					Package: 2,
				},
			},
			responseStatus: http.StatusBadRequest,
			responseBody:   `{"type":"validation_error","title":"Bad Request","detail":"invalid connector payload"}`,
			expectedError:  ErrCreateConnector,
		},
		"500 internal server error": {
			request: CreateConnectorRequest{
				Body: CreateConnectorBody{
					Name:    "error-connector",
					Package: 2,
				},
			},
			responseStatus: http.StatusInternalServerError,
			responseBody:   `{"type":"error","title":"Internal Server Error","detail":"backend failure"}`,
			expectedError:  ErrCreateConnector,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			requestMade := false
			client, server := mockAPIClient(t, func(w http.ResponseWriter, r *http.Request) {
				requestMade = true
				assert.Equal(t, http.MethodPost, r.Method)
				assert.Equal(t, "/crux/v1/mgmt-pop/agents", r.URL.Path)
				assert.Equal(t, test.request.ContractID, r.URL.Query().Get("contractId"))
				assert.Contains(t, r.Header.Get("Content-Type"), "application/json")

				var requestBody CreateConnectorBody
				mustDecodeJSONBody(t, r, &requestBody)
				assert.Equal(t, test.request.Body, requestBody)

				w.WriteHeader(test.responseStatus)
				mustWriteString(t, w, test.responseBody)
			})
			defer server.Close()

			result, err := client.CreateConnector(context.Background(), test.request)

			if test.validationField != "" {
				requireValidationError(t, err, test.expectedError, test.validationField)
				assert.Nil(t, result)
				assert.False(t, requestMade)
				return
			}

			if test.expectedError != nil {
				requireRootError(t, err, test.expectedError)
				assert.Nil(t, result)
				return
			}

			require.NoError(t, err)
			assert.Equal(t, test.expectedResponse, result)
		})
	}
}
