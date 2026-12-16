/*
Copyright © 2024 netr0m <netr0m@pm.me>
*/
package pim

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockClient struct{ mock.Mock }

func newMockClient() *mockClient { return &mockClient{} }

func (m *mockClient) GetAccessToken(scope string) string {
	args := m.Called(scope)
	return args.String(0)
}

func (m *mockClient) GetGraphAccessToken(scopes []string) string {
	args := m.Called(scopes)
	return args.String(0)
}

func TestGetGraphAccessToken(t *testing.T) {
	m := newMockClient()
	scopes := []string{"https://graph.microsoft.com/.default"}

	m.On("GetGraphAccessToken", scopes).Return(TEST_DUMMY_JWT)

	token := GetGraphAccessToken(scopes, m)

	assert.Equal(t, TEST_DUMMY_JWT, token)
	m.AssertCalled(t, "GetGraphAccessToken", scopes)
}

func TestGetAccessToken(t *testing.T) {
	m := newMockClient()

	m.On("GetAccessToken", ARM_GLOBAL_BASE_URL).Return(TEST_DUMMY_JWT)

	token := GetAccessToken(ARM_GLOBAL_BASE_URL, m)

	if !strings.HasPrefix(token, "ey") {
		t.Errorf("expected token to start with 'ey', got %s", token)
	}

	m.AssertCalled(t, "GetAccessToken", ARM_GLOBAL_BASE_URL)
}

func TestGetUserInfo(t *testing.T) {
	m := newMockClient()

	m.On("GetAccessToken", ARM_GLOBAL_BASE_URL).Return(TEST_DUMMY_JWT)

	token := GetAccessToken(ARM_GLOBAL_BASE_URL, m)
	userInfo := GetUserInfo(token)

	if userInfo.Email != TEST_DUMMY_PRINCIPAL_EMAIL {
		t.Errorf("unexpected value for userInfo.Email, got %s", userInfo.Email)
	}
}

func (m *mockClient) GetEligibleResourceAssignments(token string) *ResourceAssignmentResponse {
	args := m.Called(token)
	return args.Get(0).(*ResourceAssignmentResponse)
}

func TestGetEligibleResourceAssignments(t *testing.T) {
	m := newMockClient()

	m.On("GetEligibleResourceAssignments", TEST_DUMMY_JWT).Return(EligibleResourceAssignmentsDummyData)

	eligibleResourceAssignments := GetEligibleResourceAssignments(TEST_DUMMY_JWT, m)

	if len(eligibleResourceAssignments.Value) != 4 {
		t.Errorf("expected 4 eligible resource assignments, got %v", len(eligibleResourceAssignments.Value))
	}
	for _, governanceRole := range eligibleResourceAssignments.Value {
		_principalId := governanceRole.Properties.ExpandedProperties.Principal.Id
		if _principalId != TEST_DUMMY_PRINCIPAL_ID {
			t.Errorf("expected resource Properties.ExpandedProperties.Principal.Id to be %s, got %s", TEST_DUMMY_PRINCIPAL_ID, _principalId)
		}
	}
	// Check resource name
	_resourceName := eligibleResourceAssignments.Value[1].Properties.ExpandedProperties.Scope.DisplayName
	if _resourceName != TEST_DUMMY_SUBSCRIPTION_1_NAME {
		t.Errorf("expected resource Properties.ExpandedProperties.Scope.DisplayName to be %s, got %s", TEST_DUMMY_SUBSCRIPTION_1_NAME, _resourceName)
	}
	// Check role name
	_roleName := eligibleResourceAssignments.Value[2].Properties.ExpandedProperties.RoleDefinition.DisplayName
	if _roleName != TEST_DUMMY_ROLE_1_NAME {
		t.Errorf("expected resource Properties.ExpandedProperties.RoleDefinition.DisplayName to be %s, got %s", TEST_DUMMY_ROLE_1_NAME, _roleName)
	}
}

func (m *mockClient) GetEligibleGovernanceRoleAssignments(roleType string, subjectId string, token string) *GovernanceRoleAssignmentResponse {
	args := m.Called(roleType, subjectId, token)
	return args.Get(0).(*GovernanceRoleAssignmentResponse)
}

func TestGetEligibleGovernanceRoleAssignmentsAADGroup(t *testing.T) {
	m := newMockClient()

	m.On("GetEligibleGovernanceRoleAssignments", ROLE_TYPE_AAD_GROUPS, TEST_DUMMY_PRINCIPAL_ID, TEST_DUMMY_JWT).Return(EligibleGovernanceRoleAssignmentsDummyData)

	eligibleGovernanceRoleAssignments := GetEligibleGovernanceRoleAssignments(ROLE_TYPE_AAD_GROUPS, TEST_DUMMY_PRINCIPAL_ID, TEST_DUMMY_JWT, m)

	if len(eligibleGovernanceRoleAssignments.Value) != 3 {
		t.Errorf("expected 3 eligible governance role assignments, got %v", len(eligibleGovernanceRoleAssignments.Value))
	}
	for _, governanceRole := range eligibleGovernanceRoleAssignments.Value {
		if governanceRole.SubjectId != TEST_DUMMY_PRINCIPAL_ID {
			t.Errorf("expected governance role SubjectId to be %s, got %s", TEST_DUMMY_PRINCIPAL_ID, governanceRole.SubjectId)
		}
	}
	// Check group name
	_groupName := eligibleGovernanceRoleAssignments.Value[1].RoleDefinition.Resource.DisplayName
	if _groupName != TEST_DUMMY_GROUP_1_NAME {
		t.Errorf("expected governance role RoleDefinition.Resource.DisplayName to be %s, got %s", TEST_DUMMY_GROUP_1_NAME, _groupName)
	}
	// Check role name
	_roleName := eligibleGovernanceRoleAssignments.Value[2].RoleDefinition.DisplayName
	if _roleName != TEST_DUMMY_ROLE_1_NAME {
		t.Errorf("expected governance role RoleDefinition.DisplayName to be %s, got %s", TEST_DUMMY_ROLE_1_NAME, _roleName)
	}
}

func (m *mockClient) ValidateResourceAssignmentRequest(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string) bool {
	args := m.Called(scope, resourceAssignmentRequest, token)
	return args.Bool(0)
}

func TestValidateResourceAssignmentRequest(t *testing.T) {
	m := newMockClient()

	resourceAssignment := &EligibleResourceAssignmentsDummyData.Value[0]
	scope, resourceAssignmentRequest := CreateResourceAssignmentRequest(TEST_DUMMY_PRINCIPAL_ID, resourceAssignment, 30, "", "", "test", "Test", "1337")

	m.On("ValidateResourceAssignmentRequest", scope, resourceAssignmentRequest, TEST_DUMMY_JWT).Return(true)

	isValid := ValidateResourceAssignmentRequest(scope, resourceAssignmentRequest, TEST_DUMMY_JWT, m)

	if !isValid {
		t.Errorf("expected resource assignment request validation to be successful, got %v", isValid)
	}
}

func (m *mockClient) ValidateGovernanceRoleAssignmentRequest(roleType string, roleAssignmentRequest *GovernanceRoleAssignmentRequest, token string) bool {
	args := m.Called(roleType, roleAssignmentRequest, token)
	return args.Bool(0)
}

func TestValidateGovernanceRoleAssignmentRequest(t *testing.T) {
	m := newMockClient()

	governanceRoleAssignment := &EligibleGovernanceRoleAssignmentsDummyData.Value[0]
	roleType, governanceRoleAssignmentRequest := CreateGovernanceRoleAssignmentRequest(TEST_DUMMY_PRINCIPAL_ID, ROLE_TYPE_AAD_GROUPS, governanceRoleAssignment, 30, "", "", "test", "Test", "1337")

	m.On("ValidateGovernanceRoleAssignmentRequest", roleType, governanceRoleAssignmentRequest, TEST_DUMMY_JWT).Return(true)

	isValid := ValidateGovernanceRoleAssignmentRequest(roleType, governanceRoleAssignmentRequest, TEST_DUMMY_JWT, m)

	if !isValid {
		t.Errorf("expected governance role assignment request validation to be successful, got %v", isValid)
	}
}

func (m *mockClient) RequestResourceAssignment(scope string, resourceAssignmentRequest *ResourceAssignmentRequestRequest, token string) *ResourceAssignmentRequestResponse {
	args := m.Called(scope, resourceAssignmentRequest, token)
	return args.Get(0).(*ResourceAssignmentRequestResponse)
}

func TestRequestResourceAssignment(t *testing.T) {
	m := newMockClient()

	resourceAssignment := &EligibleResourceAssignmentsDummyData.Value[0]
	scope, resourceAssignmentRequest := CreateResourceAssignmentRequest(TEST_DUMMY_PRINCIPAL_ID, resourceAssignment, DEFAULT_DURATION_MINUTES, "", "", DEFAULT_REASON, "Test", "1337")
	resourceAssignmentRequestResponse := &ResourceAssignmentRequestResponse{
		Id:   resourceAssignment.Id,
		Name: resourceAssignment.Name,
		Type: resourceAssignment.Type,
		Properties: &ResourceAssignmentValidationProperties{
			Scope:              scope,
			PrincipalId:        resourceAssignmentRequest.Properties.PrincipalId,
			Status:             "Active",
			ScheduleInfo:       resourceAssignmentRequest.Properties.ScheduleInfo,
			Justification:      DEFAULT_REASON,
			TicketInfo:         resourceAssignmentRequest.Properties.TicketInfo,
			RoleDefinitionId:   resourceAssignmentRequest.Properties.RoleDefinitionId,
			ExpandedProperties: resourceAssignment.Properties.ExpandedProperties,
		},
	}

	m.On("RequestResourceAssignment", scope, resourceAssignmentRequest, TEST_DUMMY_JWT).Return(resourceAssignmentRequestResponse)

	requestResponse := RequestResourceAssignment(scope, resourceAssignmentRequest, TEST_DUMMY_JWT, m)
	expectedDuration := fmt.Sprintf("PT%dM", DEFAULT_DURATION_MINUTES)

	assert.Equal(t, requestResponse.Properties.Justification, DEFAULT_REASON, "expected resource assignment request justification to be %s, got %s", DEFAULT_REASON, requestResponse.Properties.Justification)
	assert.Equal(t, requestResponse.Properties.PrincipalId, TEST_DUMMY_PRINCIPAL_ID, "expected resource assignment request principal ID to be %s, got %s", TEST_DUMMY_PRINCIPAL_ID, requestResponse.Properties.PrincipalId)
	assert.Equal(t, requestResponse.Properties.Status, "Active", "expected resource assignment request status to be %s, got %s", "Active", requestResponse.Properties.Status)
	assert.Equal(t, requestResponse.Properties.ScheduleInfo.Expiration.Duration, expectedDuration, "expected resource assignment request expiration duration to be %s, got %s", expectedDuration, requestResponse.Properties.Status)
}

func (m *mockClient) RequestGovernanceRoleAssignment(roleType string, governanceRoleAssignmentRequest *GovernanceRoleAssignmentRequest, token string) *GovernanceRoleAssignmentRequestResponse {
	args := m.Called(roleType, governanceRoleAssignmentRequest, token)
	return args.Get(0).(*GovernanceRoleAssignmentRequestResponse)
}

func TestRequestGovernanceRoleAssignmentAADGroup(t *testing.T) {
	m := newMockClient()

	governanceRoleAssignment := &EligibleGovernanceRoleAssignmentsDummyData.Value[0]
	roleType, governanceRoleAssignmentRequest := CreateGovernanceRoleAssignmentRequest(TEST_DUMMY_PRINCIPAL_ID, ROLE_TYPE_AAD_GROUPS, governanceRoleAssignment, DEFAULT_DURATION_MINUTES, "", "", DEFAULT_REASON, "Test", "1337")
	governanceRoleAssignmentRequestResponse := &GovernanceRoleAssignmentRequestResponse{
		Id:            governanceRoleAssignment.Id,
		Status:        "Granted",
		PrincipalId:   governanceRoleAssignmentRequest.PrincipalId,
		GroupId:       governanceRoleAssignmentRequest.GroupId,
		AccessId:      governanceRoleAssignmentRequest.AccessId,
		Justification: DEFAULT_REASON,
		ScheduleInfo:  governanceRoleAssignmentRequest.ScheduleInfo,
		TicketInfo:    governanceRoleAssignmentRequest.TicketInfo,
	}

	m.On("RequestGovernanceRoleAssignment", ROLE_TYPE_AAD_GROUPS, governanceRoleAssignmentRequest, TEST_DUMMY_JWT).Return(governanceRoleAssignmentRequestResponse)

	requestResponse := RequestGovernanceRoleAssignment(roleType, governanceRoleAssignmentRequest, TEST_DUMMY_JWT, m)
	expectedDuration := fmt.Sprintf("PT%dM", DEFAULT_DURATION_MINUTES)

	assert.Equal(t, requestResponse.Justification, DEFAULT_REASON, "expected governance role assignment request justification to be %s, got %s", DEFAULT_REASON, requestResponse.Justification)
	assert.Equal(t, requestResponse.PrincipalId, TEST_DUMMY_PRINCIPAL_ID, "expected governance role assignment request principal ID to be %s, got %s", TEST_DUMMY_PRINCIPAL_ID, requestResponse.PrincipalId)
	assert.Equal(t, requestResponse.Status, "Granted", "expected governance role assignment request status to be %s, got %s", "Granted", requestResponse.Status)
	assert.Equal(t, requestResponse.ScheduleInfo.Expiration.Duration, expectedDuration, "expected governance role assignment request expiration duration to be %s, got %s", expectedDuration, requestResponse.ScheduleInfo.Expiration.Duration)
}

func (m *mockClient) GetResourceAssignmentRequests(filter string, token string) *ResourceAssignmentRequestListResponse {
	args := m.Called(filter, token)
	return args.Get(0).(*ResourceAssignmentRequestListResponse)
}

func TestGetResourceAssignmentRequests(t *testing.T) {
	m := newMockClient()

	m.On("GetResourceAssignmentRequests", REQUEST_FILTER_AS_APPROVER, TEST_DUMMY_JWT).Return(ResourceAssignmentRequestsDummyData)

	requests := GetResourceAssignmentRequests(REQUEST_FILTER_AS_APPROVER, TEST_DUMMY_JWT, m)

	assert.Len(t, requests.Value, 3)
	m.AssertCalled(t, "GetResourceAssignmentRequests", REQUEST_FILTER_AS_APPROVER, TEST_DUMMY_JWT)
}

func (m *mockClient) GetRoleAssignmentApprovalSteps(approvalId string, token string) *RoleAssignmentApprovalStepListResponse {
	args := m.Called(approvalId, token)
	return args.Get(0).(*RoleAssignmentApprovalStepListResponse)
}

func TestGetRoleAssignmentApprovalSteps(t *testing.T) {
	m := newMockClient()

	m.On("GetRoleAssignmentApprovalSteps", TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_JWT).Return(RoleAssignmentApprovalStepsDummyData)

	approvalSteps := GetRoleAssignmentApprovalSteps(TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_JWT, m)

	assert.Len(t, approvalSteps.Value, 2)
	assert.Equal(t, approvalSteps.Value[1].Name, TEST_DUMMY_APPROVAL_1_STAGE_2_ID, "expected the second approval stage to be %s, got %s", TEST_DUMMY_APPROVAL_1_STAGE_2_ID, approvalSteps.Value[1].Name)
	m.AssertCalled(t, "GetRoleAssignmentApprovalSteps", TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_JWT)
}

func (m *mockClient) ReviewRoleAssignmentApprovalStep(approvalId string, stageId string, review *RoleAssignmentApprovalStepReviewRequest, token string) *RoleAssignmentApprovalStep {
	args := m.Called(approvalId, stageId, review, token)
	return args.Get(0).(*RoleAssignmentApprovalStep)
}

func TestReviewRoleAssignmentApprovalStep(t *testing.T) {
	m := newMockClient()
	review := CreateRoleAssignmentApprovalStepReview(REVIEW_RESULT_APPROVE, TEST_DUMMY_APPROVAL_REVIEW_REASON)

	m.On("ReviewRoleAssignmentApprovalStep", TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_APPROVAL_1_STAGE_2_ID, review, TEST_DUMMY_JWT).Return(RoleAssignmentApprovalStepApprovedDummyData)

	reviewResponse := ReviewRoleAssignmentApprovalStep(TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_APPROVAL_1_STAGE_2_ID, review, TEST_DUMMY_JWT, m)

	assert.Equal(t, review.Properties.ReviewResult, REVIEW_RESULT_APPROVE, "expected the review result sent to be %s, got %s", REVIEW_RESULT_APPROVE, review.Properties.ReviewResult)
	assert.Equal(t, review.Properties.Justification, TEST_DUMMY_APPROVAL_REVIEW_REASON, "expected the justification sent to be %s, got %s", TEST_DUMMY_APPROVAL_REVIEW_REASON, review.Properties.Justification)
	assert.Equal(t, reviewResponse.Properties.ReviewResult, REVIEW_RESULT_APPROVE, "expected the recorded review result to be %s, got %s", REVIEW_RESULT_APPROVE, reviewResponse.Properties.ReviewResult)
	assert.Equal(t, reviewResponse.Properties.Status, "Completed", "expected the approval stage status to be %s, got %s", "Completed", reviewResponse.Properties.Status)
	m.AssertCalled(t, "ReviewRoleAssignmentApprovalStep", TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_APPROVAL_1_STAGE_2_ID, review, TEST_DUMMY_JWT)
}

// Azure PIM replies with '204 No Content' once an approval decision is recorded, which must not
// be treated as a failed request
func TestRequestWithEmptyResponseBody(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer server.Close()

	responseModel := &RoleAssignmentApprovalStep{}
	_ = Request(&PIMRequest{
		Url:    server.URL,
		Token:  TEST_DUMMY_JWT,
		Method: "PATCH",
	}, responseModel)

	assert.Nil(t, responseModel.Properties, "expected an empty response body to leave the response model untouched")
}
