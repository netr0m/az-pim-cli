/*
Copyright © 2023 netr0m <netr0m@pm.me>
*/
package pim

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"net/url"
	"os"

	"github.com/Azure/azure-sdk-for-go/sdk/azcore/policy"
	"github.com/Azure/azure-sdk-for-go/sdk/azidentity"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/netr0m/az-pim-cli/pkg/common"
)

// Azure Client interface
type Client interface {
	GetAccessToken(scope string) string
	GetGraphAccessToken(scopes []string) string
	GetEligibleResourceAssignments(token string) *ResourceAssignmentResponse
	GetEligibleGovernanceRoleAssignments(roleType string, subjectId string, token string) *GovernanceRoleAssignmentResponse
	GetResourceAssignmentRequests(filter string, token string) *ResourceAssignmentRequestListResponse
	GetRoleAssignmentApprovalSteps(approvalId string, token string) *RoleAssignmentApprovalStepListResponse
	ReviewRoleAssignmentApprovalStep(approvalId string, stageId string, review *RoleAssignmentApprovalStepReviewRequest, token string) *RoleAssignmentApprovalStep
	ValidateResourceAssignmentRequest(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string) bool
	ValidateGovernanceRoleAssignmentRequest(roleType string, roleAssignmentRequest *GovernanceRoleAssignmentRequest, token string) bool
	RequestResourceAssignment(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string) *ResourceAssignmentRequestResponse
	RequestGovernanceRoleAssignment(roleType string, governanceRoleAssignmentRequest *GovernanceRoleAssignmentRequest, token string) *GovernanceRoleAssignmentRequestResponse
}

// Azure Client implementation
type AzureClient struct {
	ARMBaseURL         string
	GraphBaseURL       string
	GraphAuthorityHost string
	ClientID           string
	TenantID           string
	AuthMethod         string
}

// Implementation of the GetAccessToken call
func (c AzureClient) GetAccessToken(scope string) string {
	cred, err := azidentity.NewAzureCLICredential(nil)
	if err != nil {
		_error := common.Error{
			Operation: "GetAccessToken",
			Message:   err.Error(),
			Err:       err,
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}
	tokenOpts := policy.TokenRequestOptions{
		Scopes: []string{
			scope,
		},
	}
	token, err := cred.GetToken(context.Background(), tokenOpts)
	if err != nil {
		_error := common.Error{
			Operation: "GetAccessToken",
			Message:   err.Error(),
			Status:    "401",
			Err:       err,
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	return token.Token
}

func GetAccessToken(scope string, c Client) string {
	return c.GetAccessToken(scope)
}

// Implementation of the GetGraphAccessToken call
func (c AzureClient) GetGraphAccessToken(scopes []string) string {
	cachePath, err := graphTokenCachePath()
	if err != nil {
		_error := common.Error{
			Operation: "GetGraphAccessToken",
			Message:   err.Error(),
			Err:       err,
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	token, err := acquireGraphToken(c.ClientID, c.TenantID, scopes, cachePath, c.GraphAuthorityHost, c.AuthMethod)
	if err != nil {
		_error := common.Error{
			Operation: "GetGraphAccessToken",
			Message:   err.Error(),
			Status:    "401",
			Err:       err,
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	return token
}

func GetGraphAccessToken(scopes []string, c Client) string {
	return c.GetGraphAccessToken(scopes)
}

func GetUserInfo(token string) AzureUserInfo {
	// Decode token
	decoded, err := jwt.ParseWithClaims(token, &AzureUserInfoClaims{}, nil)
	if decoded == nil {
		_error := common.Error{
			Operation: "GetUserInfo",
			Message:   err.Error(),
			Err:       err,
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	// Parse claims
	claims := decoded.Claims.(*AzureUserInfoClaims)

	return claims.AzureUserInfo
}

func handleRequestErr(_error *common.Error, err error, req *http.Request) {
	_error.Message = err.Error()
	_error.Err = err
	_error.Request = req
	slog.Error(_error.Error())
	slog.Debug(_error.Debug())
	os.Exit(1)
}

func Request(request *PIMRequest, responseModel any) any {
	// Prepare request body
	var req *http.Request
	var err error
	var payloadBytes []byte
	_error := common.Error{
		Operation: "Request",
	}

	if request.Payload != nil {
		payloadBytes, err = json.Marshal(request.Payload)
		if err != nil {
			handleRequestErr(&_error, err, req)
		}
		req, err = http.NewRequest(request.Method, request.Url, bytes.NewReader(payloadBytes))
		if err != nil {
			handleRequestErr(&_error, err, req)
		}
	} else {
		req, err = http.NewRequest(request.Method, request.Url, nil)
		if err != nil {
			handleRequestErr(&_error, err, req)
		}
	}
	_error.Request = string(payloadBytes)

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Bearer %s", request.Token))

	// Prepare request parameters
	query := req.URL.Query()
	for k, v := range request.Params {
		query.Add(k, v)
	}
	req.URL.RawQuery = query.Encode()

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		_error.Message = err.Error()
		_error.Err = err
		slog.Error(_error.Error())
		slog.Debug(_error.Debug())
		os.Exit(1)
	}
	defer func() {
		if err := res.Body.Close(); err != nil {
			slog.Error(fmt.Sprintf("Failed to close response body: %v", err))
		}
	}()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		_error.Message = err.Error()
		_error.Status = res.Status
		_error.Err = err
		_error.Response = res
		slog.Error(_error.Error())
		slog.Debug(_error.Debug())
		os.Exit(1)
	}

	// Handle upstream error responses
	if res.StatusCode >= 400 {
		message := string(body)
		_error.Message = message
		_error.Status = res.Status
		_error.Err = err
		_error.Response = res
		slog.Error(_error.Error())
		slog.Debug(_error.Debug())
		os.Exit(1)
	}

	// Some endpoints reply with no content (e.g. '204 No Content' when recording an approval
	// decision), leaving nothing to unmarshal
	if len(bytes.TrimSpace(body)) == 0 {
		return responseModel
	}

	err = json.Unmarshal(body, responseModel)
	if err != nil {
		_error.Message = err.Error()
		_error.Status = res.Status
		_error.Err = err
		_error.Response = res
		slog.Error(_error.Error())
		slog.Debug(_error.Debug())
		os.Exit(1)
	}

	return responseModel
}

func (c AzureClient) GetEligibleResourceAssignments(token string) *ResourceAssignmentResponse {
	params := map[string]string{
		"api-version": AZ_PIM_API_VERSION,
		"$filter":     "asTarget()",
	}
	responseModel := &ResourceAssignmentResponse{}
	_ = Request(&PIMRequest{
		Url:    fmt.Sprintf("%s/%s/roleEligibilityScheduleInstances", c.ARMBaseURL, ARM_BASE_PATH),
		Token:  token,
		Method: "GET",
		Params: params,
	}, responseModel)

	return responseModel
}

func GetEligibleResourceAssignments(token string, c Client) *ResourceAssignmentResponse {
	return c.GetEligibleResourceAssignments(token)
}

// GetResourceAssignmentRequests lists Azure resource role assignment requests matching the given
// filter (e.g. REQUEST_FILTER_AS_APPROVER or REQUEST_FILTER_AS_TARGET)
func (c AzureClient) GetResourceAssignmentRequests(filter string, token string) *ResourceAssignmentRequestListResponse {
	params := map[string]string{
		"api-version": AZ_PIM_API_VERSION,
		"$filter":     filter,
	}
	responseModel := &ResourceAssignmentRequestListResponse{}
	_ = Request(&PIMRequest{
		Url:    fmt.Sprintf("%s/%s/roleAssignmentScheduleRequests", c.ARMBaseURL, ARM_BASE_PATH),
		Token:  token,
		Method: "GET",
		Params: params,
	}, responseModel)

	return responseModel
}

func GetResourceAssignmentRequests(filter string, token string, c Client) *ResourceAssignmentRequestListResponse {
	return c.GetResourceAssignmentRequests(filter, token)
}

// GetRoleAssignmentApprovalSteps lists the approval stages of the given role assignment approval
func (c AzureClient) GetRoleAssignmentApprovalSteps(approvalId string, token string) *RoleAssignmentApprovalStepListResponse {
	params := map[string]string{
		"api-version": AZ_PIM_APPROVAL_API_VERSION,
	}
	responseModel := &RoleAssignmentApprovalStepListResponse{}
	_ = Request(&PIMRequest{
		Url:    fmt.Sprintf("%s/%s/roleAssignmentApprovals/%s/stages", c.ARMBaseURL, ARM_BASE_PATH, NormalizeResourceId(approvalId)),
		Token:  token,
		Method: "GET",
		Params: params,
	}, responseModel)

	return responseModel
}

func GetRoleAssignmentApprovalSteps(approvalId string, token string, c Client) *RoleAssignmentApprovalStepListResponse {
	return c.GetRoleAssignmentApprovalSteps(approvalId, token)
}

// ReviewRoleAssignmentApprovalStep records an approve/deny decision on the given role assignment approval stage
func (c AzureClient) ReviewRoleAssignmentApprovalStep(approvalId string, stageId string, review *RoleAssignmentApprovalStepReviewRequest, token string) *RoleAssignmentApprovalStep {
	params := map[string]string{
		"api-version": AZ_PIM_APPROVAL_API_VERSION,
	}
	responseModel := &RoleAssignmentApprovalStep{}
	_ = Request(&PIMRequest{
		Url:     fmt.Sprintf("%s/%s/roleAssignmentApprovals/%s/stages/%s", c.ARMBaseURL, ARM_BASE_PATH, NormalizeResourceId(approvalId), NormalizeResourceId(stageId)),
		Token:   token,
		Method:  "PATCH",
		Payload: review,
		Params:  params,
	}, responseModel)

	return responseModel
}

func ReviewRoleAssignmentApprovalStep(approvalId string, stageId string, review *RoleAssignmentApprovalStepReviewRequest, token string, c Client) *RoleAssignmentApprovalStep {
	return c.ReviewRoleAssignmentApprovalStep(approvalId, stageId, review, token)
}

func (c AzureClient) GetEligibleGovernanceRoleAssignments(roleType string, subjectId string, token string) *GovernanceRoleAssignmentResponse {
	if !IsGovernanceRoleType(roleType) {
		_error := common.Error{
			Operation: "GetEligibleGovernanceRoleAssignments",
			Message:   "Invalid role type specified.",
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	responseModel := &GovernanceRoleAssignmentResponse{}
	principalFilter := fmt.Sprintf("principalId eq '%s'", subjectId)

	switch roleType {
	case ROLE_TYPE_ENTRA_ROLES:
		raw := &graphRoleEligibilityScheduleInstanceResponse{}
		_ = Request(&PIMRequest{
			Url:    fmt.Sprintf("%s/%s/roleManagement/directory/roleEligibilityScheduleInstances", c.GraphBaseURL, GRAPH_API_VERSION),
			Token:  token,
			Method: "GET",
			Params: map[string]string{"$filter": principalFilter, "$expand": "roleDefinition,principal"},
		}, raw)
		for _, instance := range raw.Value {
			responseModel.Value = append(responseModel.Value, instance.toGovernanceRoleAssignment(subjectId))
		}
	case ROLE_TYPE_AAD_GROUPS:
		raw := &graphGroupEligibilityScheduleInstanceResponse{}
		_ = Request(&PIMRequest{
			Url:    fmt.Sprintf("%s/%s/identityGovernance/privilegedAccess/group/eligibilityScheduleInstances", c.GraphBaseURL, GRAPH_API_VERSION),
			Token:  token,
			Method: "GET",
			Params: map[string]string{"$filter": principalFilter, "$expand": "group,principal"},
		}, raw)
		for _, instance := range raw.Value {
			responseModel.Value = append(responseModel.Value, instance.toGovernanceRoleAssignment(subjectId))
		}
	}

	return responseModel
}

func (c AzureClient) governanceRoleAssignmentScheduleRequestsURL(roleType string) string {
	if roleType == ROLE_TYPE_AAD_GROUPS {
		return fmt.Sprintf("%s/%s/identityGovernance/privilegedAccess/group/assignmentScheduleRequests", c.GraphBaseURL, GRAPH_API_VERSION)
	}
	return fmt.Sprintf("%s/%s/roleManagement/directory/roleAssignmentScheduleRequests", c.GraphBaseURL, GRAPH_API_VERSION)
}

func GetEligibleGovernanceRoleAssignments(roleType string, subjectId string, token string, c Client) *GovernanceRoleAssignmentResponse {
	return c.GetEligibleGovernanceRoleAssignments(roleType, subjectId, token)
}

func (c AzureClient) ValidateResourceAssignmentRequest(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string) bool {
	u, err := url.JoinPath(c.ARMBaseURL, scope, ARM_BASE_PATH, "roleAssignmentScheduleRequests", uuid.NewString(), "validate")
	if err != nil {
		_error := common.Error{
			Operation: "ValidateResourceAssignmentRequest",
			Message:   err.Error(),
			Err:       err,
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	params := map[string]string{
		"api-version": AZ_PIM_API_VERSION,
	}

	resourceAssignmentValidationRequest := resourceAssignmentRequest
	resourceAssignmentValidationRequest.Properties.IsValidationOnly = true

	validationResponse := &ResourceAssignmentRequestResponse{}
	_ = Request(&PIMRequest{
		Url:     u,
		Token:   token,
		Method:  "POST",
		Params:  params,
		Payload: resourceAssignmentValidationRequest,
	}, validationResponse)

	return validationResponse.CheckResourceAssignmentResult(resourceAssignmentValidationRequest)
}

func ValidateResourceAssignmentRequest(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string, c Client) bool {
	return c.ValidateResourceAssignmentRequest(scope, resourceAssignmentRequest, token)
}

func (c AzureClient) ValidateGovernanceRoleAssignmentRequest(roleType string, roleAssignmentRequest *GovernanceRoleAssignmentRequest, token string) bool {
	governanceRoleAssignmentValidationRequest := roleAssignmentRequest
	governanceRoleAssignmentValidationRequest.IsValidationOnly = true

	validationResponse := &GovernanceRoleAssignmentRequestResponse{}
	_ = Request(&PIMRequest{
		Url:     c.governanceRoleAssignmentScheduleRequestsURL(roleType),
		Token:   token,
		Method:  "POST",
		Payload: governanceRoleAssignmentValidationRequest,
	}, validationResponse)

	return validationResponse.CheckGovernanceRoleAssignmentResult(governanceRoleAssignmentValidationRequest)
}

func ValidateGovernanceRoleAssignmentRequest(roleType string, roleAssignmentRequest *GovernanceRoleAssignmentRequest, token string, c Client) bool {
	return c.ValidateGovernanceRoleAssignmentRequest(roleType, roleAssignmentRequest, token)
}

func (c AzureClient) RequestResourceAssignment(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string) *ResourceAssignmentRequestResponse {
	u, err := url.JoinPath(c.ARMBaseURL, scope, ARM_BASE_PATH, "roleAssignmentScheduleRequests", uuid.NewString())
	if err != nil {
		_error := common.Error{
			Operation: "RequestResourceAssignment",
			Message:   err.Error(),
			Err:       err,
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	params := map[string]string{
		"api-version": AZ_PIM_API_VERSION,
	}

	responseModel := &ResourceAssignmentRequestResponse{}
	_ = Request(&PIMRequest{
		Url:     u,
		Token:   token,
		Method:  "PUT",
		Params:  params,
		Payload: resourceAssignmentRequest,
	}, responseModel)

	responseModel.CheckResourceAssignmentResult(resourceAssignmentRequest)

	return responseModel
}

func RequestResourceAssignment(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string, c Client) *ResourceAssignmentRequestResponse {
	return c.RequestResourceAssignment(scope, resourceAssignmentRequest, token)
}

func (c AzureClient) RequestGovernanceRoleAssignment(roleType string, governanceRoleAssignmentRequest *GovernanceRoleAssignmentRequest, token string) *GovernanceRoleAssignmentRequestResponse {
	responseModel := &GovernanceRoleAssignmentRequestResponse{}
	_ = Request(&PIMRequest{
		Url:     c.governanceRoleAssignmentScheduleRequestsURL(roleType),
		Token:   token,
		Method:  "POST",
		Payload: governanceRoleAssignmentRequest,
	}, responseModel)

	responseModel.CheckGovernanceRoleAssignmentResult(governanceRoleAssignmentRequest)

	return responseModel
}

func RequestGovernanceRoleAssignment(roleType string, governanceRoleAssignmentRequest *GovernanceRoleAssignmentRequest, token string, c Client) *GovernanceRoleAssignmentRequestResponse {
	return c.RequestGovernanceRoleAssignment(roleType, governanceRoleAssignmentRequest, token)
}
