/*
Copyright © 2024 netr0m <netr0m@pm.me>
*/
package utils

import (
	"strings"
	"testing"

	"github.com/netr0m/az-pim-cli/pkg/pim"
	"github.com/stretchr/testify/assert"
)

func TestPrintEligibleResources(t *testing.T) {
	PrintEligibleResources(pim.EligibleResourceAssignmentsDummyData)
}

func TestPrintEligibleGovernanceRoles(t *testing.T) {
	PrintEligibleGovernanceRoles(pim.EligibleGovernanceRoleAssignmentsDummyData)
}

func TestGetResourceAssignment(t *testing.T) {
	var sub1role1 = GetResourceAssignment(pim.TEST_DUMMY_SUBSCRIPTION_1_NAME, "", pim.TEST_DUMMY_ROLE_1_NAME, pim.EligibleResourceAssignmentsDummyData)
	assert.EqualValues(t, sub1role1, &pim.EligibleResourceAssignmentsDummyData.Value[0], "resulting resource assignment does not match expected assignment")
	var sub1role2 = GetResourceAssignment(pim.TEST_DUMMY_SUBSCRIPTION_1_NAME, "", pim.TEST_DUMMY_ROLE_2_NAME, pim.EligibleResourceAssignmentsDummyData)
	assert.EqualValues(t, sub1role2, &pim.EligibleResourceAssignmentsDummyData.Value[1], "resulting resource assignment does not match expected assignment")
	var sub2 = GetResourceAssignment(pim.TEST_DUMMY_SUBSCRIPTION_2_NAME, "", "", pim.EligibleResourceAssignmentsDummyData)
	assert.EqualValues(t, sub2, &pim.EligibleResourceAssignmentsDummyData.Value[2], "resulting resource assignment does not match expected assignment")
	assert.Equal(t, sub2.Properties.ExpandedProperties.Scope.DisplayName, pim.TEST_DUMMY_SUBSCRIPTION_2_NAME, "resulting resource assignment scope name does not match expected name")

	var subprefix = GetResourceAssignment("", "azure res", "", pim.EligibleResourceAssignmentsDummyData)
	assert.EqualValues(t, subprefix, &pim.EligibleResourceAssignmentsDummyData.Value[3], "resulting resource assignment does not match expected assignment")
}

func TestGetGovernanceRoleAssignmentAADGroup(t *testing.T) {
	var grp1role1 = GetGovernanceRoleAssignment(pim.TEST_DUMMY_GROUP_1_NAME, "", pim.TEST_DUMMY_ROLE_1_NAME, pim.EligibleGovernanceRoleAssignmentsDummyData)
	assert.EqualValues(t, grp1role1, &pim.EligibleGovernanceRoleAssignmentsDummyData.Value[0], "resulting governance role assignment does not match expected assignment")
	var grp1role2 = GetGovernanceRoleAssignment(pim.TEST_DUMMY_GROUP_1_NAME, "", pim.TEST_DUMMY_ROLE_2_NAME, pim.EligibleGovernanceRoleAssignmentsDummyData)
	assert.EqualValues(t, grp1role2, &pim.EligibleGovernanceRoleAssignmentsDummyData.Value[1], "resulting governance role assignment does not match expected assignment")
	assert.Equal(t, grp1role2.RoleDefinition.DisplayName, pim.TEST_DUMMY_ROLE_2_NAME, "resulting governance role assignment role name does not match expected name")
	var grp2role1 = GetGovernanceRoleAssignment(pim.TEST_DUMMY_GROUP_2_NAME, "", pim.TEST_DUMMY_ROLE_1_NAME, pim.EligibleGovernanceRoleAssignmentsDummyData)
	assert.EqualValues(t, grp2role1, &pim.EligibleGovernanceRoleAssignmentsDummyData.Value[2], "resulting governance role assignment does not match expected assignment")
	assert.Equal(t, grp2role1.RoleDefinition.Resource.DisplayName, pim.TEST_DUMMY_GROUP_2_NAME, "resulting governance role assignment resource name does not match expected name")

	var grpprefix = GetGovernanceRoleAssignment("", "group", "", pim.EligibleGovernanceRoleAssignmentsDummyData)
	assert.EqualValues(t, grpprefix, &pim.EligibleGovernanceRoleAssignmentsDummyData.Value[0], "resulting governance role assignment does not match expected assignment")
}

func TestPrintResourceAssignmentRequests(t *testing.T) {
	PrintResourceAssignmentRequests(pim.ResourceAssignmentRequestsDummyData.Value)
	PrintResourceAssignmentRequests(nil)
}

func TestFilterResourceAssignmentRequests(t *testing.T) {
	requests := pim.ResourceAssignmentRequestsDummyData
	first, second, third := requests.Value[0].Name, requests.Value[1].Name, requests.Value[2].Name

	tests := []struct {
		name         string
		resourceName string
		prefix       string
		role         string
		requestor    string
		pendingOnly  bool
		expected     []string
	}{
		{name: "no filters", expected: []string{first, second, third}},
		{name: "pending only", pendingOnly: true, expected: []string{first, third}},
		{name: "by resource name (case-insensitive)", resourceName: strings.ToUpper(pim.TEST_DUMMY_SUBSCRIPTION_2_NAME), expected: []string{second}},
		{name: "by prefix", prefix: "azure res", expected: []string{third}},
		{name: "by role", role: pim.TEST_DUMMY_ROLE_1_NAME, expected: []string{first, second}},
		{name: "by requestor name", requestor: "jane", expected: []string{first}},
		{name: "by requestor email and pending", requestor: "az-pim-cli-test@", pendingOnly: true, expected: []string{third}},
		{name: "no match", resourceName: "missing", expected: []string{}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matches := FilterResourceAssignmentRequests(tt.resourceName, tt.prefix, tt.role, tt.requestor, tt.pendingOnly, requests)
			names := []string{}
			for _, match := range matches {
				names = append(names, match.Name)
			}
			assert.Equal(t, tt.expected, names)
		})
	}
}

func TestGetResourceAssignmentRequest(t *testing.T) {
	requests := pim.ResourceAssignmentRequestsDummyData

	match := GetResourceAssignmentRequest(requests.Value[2].Name, requests)
	assert.EqualValues(t, match, &requests.Value[2], "resulting role assignment request does not match expected request")

	caseInsensitive := GetResourceAssignmentRequest(strings.ToUpper(requests.Value[0].Name), requests)
	assert.EqualValues(t, caseInsensitive, &requests.Value[0], "resulting role assignment request does not match expected request")
}

func TestGetReviewableApprovalStep(t *testing.T) {
	approvalStep := GetReviewableApprovalStep(pim.RoleAssignmentApprovalStepsDummyData)

	// The first stage is already decided and not assigned to the current user, so the second one is picked
	assert.EqualValues(t, approvalStep, &pim.RoleAssignmentApprovalStepsDummyData.Value[1], "resulting approval stage does not match expected stage")
	assert.Equal(t, approvalStep.Name, pim.TEST_DUMMY_APPROVAL_1_STAGE_2_ID, "expected the reviewable approval stage to be %s, got %s", pim.TEST_DUMMY_APPROVAL_1_STAGE_2_ID, approvalStep.Name)
}
