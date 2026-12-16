/*
Copyright © 2024 netr0m <netr0m@pm.me>
*/

package pim

import (
	"fmt"
)

// Dummy JWT
const TEST_DUMMY_JWT string = "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9.eyJhdWQiOiI2NjIxYjg4OC02YTc5LTRiNjEtYjlmOS1kMzI1YzUxZWE3OWEiLCJpc3MiOiJodHRwczovL3N0cy53aW5kb3dzLm5ldC9jYmVkZTYzOC1hM2Q5LTQ1OWYtOGY0ZS0yNGNlZDczYjRlNWUvIiwiaWF0IjoxNzMwMTE0NzE2LCJuYmYiOjE3MzAxMTQ3MTYsImV4cCI6MTczMDExODk2NCwiYWNyIjoiMSIsImFpbyI6IkFiUUFTLzlZQUFBQXVURTdHSVBZMmJrTTI4RjJIUnBtRExiSW5tUDZRTitKY3BEcDBrMnZOQ3J0QlNyZHlwbHBVMlZ0QWpxRUdTTWRrNFRtc2RjMUZWU09HNGtWL0pDaW9ydjl3eDJGT3Zob1M5cVBJSS9FcE8rN3d1dHFMYlFrd3JGd09DU2gvYnU3RXpKV1hKTEJUb1Y3Mk5RS20xc0lPeHNmdm9xQkIvbk5ZRy9SNTFEV1VZRG9vUmdsZ0R0cUduNDNEbCthN2licFNadHRudWM2ejV0VUNCQzFicEczK0lkS2lQOVY4WGhTYThtNHNNL2pWZ2s9IiwiYW1yIjpbInJzYSIsIm1mYSJdLCJhcHBpZCI6ImE0ODQ4Y2I0LTE2YTYtNDRhMi05N2QzLWU1YWUxZmRlMjQ4YSIsImFwcGlkYWNyIjoiMCIsImRldmljZWlkIjoiYmI0OTc2OTgtYWUyNS00YjdiLTkxYjktY2FlNTQxY2M4NTlmIiwiZmFtaWx5X25hbWUiOiJhei1waW0tY2xpIiwiZ2l2ZW5fbmFtZSI6ImF6LXBpbS1jbGktdGVzdCIsImdyb3VwcyI6WyIzNjk5MjNiOC0wZTY2LTRlZWEtODViNS01Y2E5OTk3Y2JkYjciXSwiaWR0eXAiOiJ1c2VyIiwiaXBhZGRyIjoiMTI3LjAuMC4xIiwibmFtZSI6ImF6LXBpbS1jbGkgdGVzdCIsIm9pZCI6IjY1OTVlMTgzLWUzMzMtNDY0Ni1hMWQxLWJjZDA2ZGIzZjIxMiIsIm9ucHJlbV9zaWQiOiJTLTEtNS0yMS0xMzM3MDAxMzMzLTEzMzczNjgyNS0xMzM3NDU1NDMtNTkxMzM3IiwicHVpZCI6IjEwMDEzMzczQkMyQkFFRDciLCJyaCI6IjAuQVM5QVBQYnR5OW1qbjBXUFRpVE8xenRPWHFjel9BRzdlRDBOcEdkMmpqTnVpUTR2QU5zLiIsInNjcCI6InVzZXJfaW1wZXJzb25hdGlvbiIsInN1YiI6IlBkWE5UNnhaUUtqb1pSeldKZWRJeEZXUTZzR2g2cU9JWmNjcjJYMC1MckEiLCJ0aWQiOiJkOTc2ZDI1Yy1kOWE1LTRhMTEtYWFhYy04Nzc0YjY3NjYyOGEiLCJ1bmlxdWVfbmFtZSI6ImF6LXBpbS1jbGktdGVzdEBuZXRyMG0uZ2l0aHViLmNvbSIsInVwbiI6ImF6LXBpbS1jbGktdGVzdEBuZXRyMG0uZ2l0aHViLmNvbSIsInV0aSI6IkN0SnhueHF6SGttR0NoZUNGT0ZaQkIiLCJ2ZXIiOiIxLjAiLCJ3aWRzIjpbImFiY2QxMzM3LTEzMzctMTMzNy0xMzM3LTc2YjE5NGU4NTUwOSJdLCJ4bXNfaWRyZWwiOiIxIDE2IiwieG1zX3RkYnIiOiJFVSJ9.0vjNDIYJirD2FUF8oGIVNw_Q4_VC432qRj3EBqmPeqU"

// Dummy principal/subject ID
const TEST_DUMMY_PRINCIPAL_ID string = "6595e183-e333-4646-a1d1-bcd06db3f212"

// Dummy principal/subject name
const TEST_DUMMY_PRINCIPAL_NAME string = "az-pim-cli test"

// Dummy principal/subject name
const TEST_DUMMY_PRINCIPAL_EMAIL string = "az-pim-cli-test@netr0m.github.com"

// Dummy role names
const (
	TEST_DUMMY_ROLE_1_NAME = "Role 1"
	TEST_DUMMY_ROLE_2_NAME = "Role 2"
)

// Dummy subscription data
const (
	TEST_DUMMY_SUBSCRIPTION_1_NAME = "Subscription 1"
	TEST_DUMMY_SUBSCRIPTION_1_ID   = "6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83"
	TEST_DUMMY_SUB_1_ROLE_1_ID     = "e7721be1-2fd0-4dc7-adff-4cc0de716f6f"
	TEST_DUMMY_SUB_1_ROLE_2_ID     = "eccdef45-ccd4-426c-937c-d1a3a43cad8e"
	TEST_DUMMY_SUBSCRIPTION_2_NAME = "Subscription 2"
	TEST_DUMMY_SUBSCRIPTION_2_ID   = "1472abc0-1996-46b0-a068-f52770a7ddc5"
	TEST_DUMMY_SUB_2_ROLE_1_ID     = "fc0b56ad-4a56-482a-bd50-eb20d84e1d61"
	TEST_DUMMY_SUBSCRIPTION_3_NAME = "Azure Resource 1"
	TEST_DUMMY_SUBSCRIPTION_3_ID   = "2e7c848b-f6d1-44f1-92b8-b1034a1d038d"
	TEST_DUMMY_SUB_3_ROLE_1_ID     = "eed43a65-3dc1-4040-a094-c0145429c729"
)

// Dummy AAD Group data
const (
	TEST_DUMMY_GROUP_1_NAME    = "Group 1"
	TEST_DUMMY_GROUP_1_ID      = "50c01cd1-0bd1-42bd-8820-01e4342bb90c"
	TEST_DUMMY_GRP_1_ROLE_1_ID = "29b079fb-7f51-42da-bb91-a8f451ff0e0f"
	TEST_DUMMY_GRP_1_ROLE_2_ID = "7d26ca21-db44-48ec-8346-0ff53a483ccf"
	TEST_DUMMY_GROUP_2_NAME    = "Group 2"
	TEST_DUMMY_GROUP_2_ID      = "f1177909-f650-4acc-94e4-8de3691e91fe"
	TEST_DUMMY_GRP_2_ROLE_1_ID = "edb0a3b5-133e-4e2d-aaf9-566b033c615a"
)

var EligibleResourceAssignmentsDummyData *ResourceAssignmentResponse = &ResourceAssignmentResponse{
	Value: []ResourceAssignment{
		{
			Id:   "3638336a-34b7-4275-a34e-096d37cac30e",
			Name: fmt.Sprintf("%s %s", TEST_DUMMY_SUBSCRIPTION_1_NAME, TEST_DUMMY_ROLE_1_NAME),
			Type: "Subscription",
			Properties: &ResourceProperties{
				ExpandedProperties: &ResourceExpandedProperties{
					Scope: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUBSCRIPTION_1_ID,
						DisplayName: TEST_DUMMY_SUBSCRIPTION_1_NAME,
					},
					RoleDefinition: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUB_1_ROLE_1_ID,
						DisplayName: TEST_DUMMY_ROLE_1_NAME,
					},
					Principal: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_PRINCIPAL_ID,
						DisplayName: TEST_DUMMY_PRINCIPAL_NAME,
						Email:       TEST_DUMMY_PRINCIPAL_EMAIL,
					},
				},
			},
		},
		{
			Id:   "cb758738-4954-4608-ad23-45087d510e6f",
			Name: fmt.Sprintf("%s %s", TEST_DUMMY_SUBSCRIPTION_1_NAME, TEST_DUMMY_ROLE_2_NAME),
			Type: "Subscription",
			Properties: &ResourceProperties{
				ExpandedProperties: &ResourceExpandedProperties{
					Scope: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUBSCRIPTION_1_ID,
						DisplayName: TEST_DUMMY_SUBSCRIPTION_1_NAME,
					},
					RoleDefinition: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUB_1_ROLE_2_ID,
						DisplayName: TEST_DUMMY_ROLE_2_NAME,
					},
					Principal: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_PRINCIPAL_ID,
						DisplayName: TEST_DUMMY_PRINCIPAL_NAME,
						Email:       TEST_DUMMY_PRINCIPAL_EMAIL,
					},
				},
			},
		},
		{
			Id:   "c973c4e3-1afc-4879-82a1-eae6447414b8",
			Name: fmt.Sprintf("%s %s", TEST_DUMMY_SUBSCRIPTION_2_NAME, TEST_DUMMY_ROLE_1_NAME),
			Type: "Subscription",
			Properties: &ResourceProperties{
				ExpandedProperties: &ResourceExpandedProperties{
					Scope: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUBSCRIPTION_2_ID,
						DisplayName: TEST_DUMMY_SUBSCRIPTION_2_NAME,
					},
					RoleDefinition: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUB_2_ROLE_1_ID,
						DisplayName: TEST_DUMMY_ROLE_1_NAME,
					},
					Principal: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_PRINCIPAL_ID,
						DisplayName: TEST_DUMMY_PRINCIPAL_NAME,
						Email:       TEST_DUMMY_PRINCIPAL_EMAIL,
					},
				},
			},
		},
		{
			Id:   "33fde24b-903b-4960-8ff2-8d611ec50ac3",
			Name: fmt.Sprintf("%s %s", TEST_DUMMY_SUBSCRIPTION_3_NAME, TEST_DUMMY_ROLE_1_NAME),
			Type: "Subscription",
			Properties: &ResourceProperties{
				ExpandedProperties: &ResourceExpandedProperties{
					Scope: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUBSCRIPTION_3_ID,
						DisplayName: TEST_DUMMY_SUBSCRIPTION_3_NAME,
					},
					RoleDefinition: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_SUB_3_ROLE_1_ID,
						DisplayName: TEST_DUMMY_ROLE_1_NAME,
					},
					Principal: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_PRINCIPAL_ID,
						DisplayName: TEST_DUMMY_PRINCIPAL_NAME,
						Email:       TEST_DUMMY_PRINCIPAL_EMAIL,
					},
				},
			},
		},
	},
}

var governanceRoleAssignmentSubject *GovernanceRoleAssignmentSubject = &GovernanceRoleAssignmentSubject{
	Id:            TEST_DUMMY_PRINCIPAL_ID,
	DisplayName:   TEST_DUMMY_PRINCIPAL_NAME,
	PrincipalName: TEST_DUMMY_PRINCIPAL_NAME,
	Email:         TEST_DUMMY_PRINCIPAL_EMAIL,
	Type:          "user",
}

var EligibleGovernanceRoleAssignmentsDummyData *GovernanceRoleAssignmentResponse = &GovernanceRoleAssignmentResponse{
	Value: []GovernanceRoleAssignment{
		{
			Id:               "38622a10-cc6c-48cf-a516-9ebbffcc5aae",
			ResourceId:       TEST_DUMMY_GROUP_1_ID,
			RoleDefinitionId: TEST_DUMMY_GRP_1_ROLE_1_ID,
			SubjectId:        TEST_DUMMY_PRINCIPAL_ID,
			RoleDefinition: &GovernanceRoleDefinition{
				Id:          TEST_DUMMY_GRP_1_ROLE_1_ID,
				Type:        "role",
				DisplayName: TEST_DUMMY_ROLE_1_NAME,
				Resource: &GovernanceRoleResource{
					Id:          TEST_DUMMY_GROUP_1_ID,
					Type:        "group",
					DisplayName: TEST_DUMMY_GROUP_1_NAME,
				},
			},
			Subject: governanceRoleAssignmentSubject,
		},
		{
			Id:               "2f6203dd-ddc5-49c3-9b1f-fa6b9f6e1d4d",
			ResourceId:       TEST_DUMMY_GROUP_1_ID,
			RoleDefinitionId: TEST_DUMMY_GRP_1_ROLE_2_ID,
			SubjectId:        TEST_DUMMY_PRINCIPAL_ID,
			RoleDefinition: &GovernanceRoleDefinition{
				Id:          TEST_DUMMY_GRP_1_ROLE_2_ID,
				Type:        "role",
				DisplayName: TEST_DUMMY_ROLE_2_NAME,
				Resource: &GovernanceRoleResource{
					Id:          TEST_DUMMY_GROUP_1_ID,
					Type:        "group",
					DisplayName: TEST_DUMMY_GROUP_1_NAME,
				},
			},
			Subject: governanceRoleAssignmentSubject,
		},
		{
			Id:               "533faa7b-5a9c-483f-b854-c01e380b4ae7",
			ResourceId:       TEST_DUMMY_GROUP_2_ID,
			RoleDefinitionId: TEST_DUMMY_GRP_2_ROLE_1_ID,
			SubjectId:        TEST_DUMMY_PRINCIPAL_ID,
			RoleDefinition: &GovernanceRoleDefinition{
				Id:          TEST_DUMMY_GRP_2_ROLE_1_ID,
				Type:        "role",
				DisplayName: TEST_DUMMY_ROLE_1_NAME,
				Resource: &GovernanceRoleResource{
					Id:          TEST_DUMMY_GROUP_2_ID,
					Type:        "group",
					DisplayName: TEST_DUMMY_GROUP_2_NAME,
				},
			},
			Subject: governanceRoleAssignmentSubject,
		},
	},
}

// Dummy requestor data
const (
	TEST_DUMMY_REQUESTOR_1_ID    = "0b7a2d8e-5d4b-4f63-9a3e-2f1c6b8e7d10"
	TEST_DUMMY_REQUESTOR_1_NAME  = "Jane Doe"
	TEST_DUMMY_REQUESTOR_1_EMAIL = "jane.doe@netr0m.github.com"
)

// Dummy approver data
const (
	TEST_DUMMY_APPROVER_1_ID    = "4d9f0c1b-8e72-4a35-b6d4-7f3e1c0a9b28"
	TEST_DUMMY_APPROVER_1_NAME  = "John Doe"
	TEST_DUMMY_APPROVER_1_EMAIL = "john.doe@netr0m.github.com"
)

// Dummy role assignment approval data. The '*_PATH' ids are the form in which a role assignment
// request refers to its approval.
const (
	TEST_DUMMY_APPROVAL_1_ID          = "5a6b7c8d-9e0f-4a1b-8c2d-3e4f5a6b7c8d"
	TEST_DUMMY_APPROVAL_1_PATH        = "/providers/Microsoft.Authorization/roleAssignmentApprovals/" + TEST_DUMMY_APPROVAL_1_ID
	TEST_DUMMY_APPROVAL_1_STAGE_1_ID  = "1f2e3d4c-5b6a-4978-8695-a4b3c2d1e0f9"
	TEST_DUMMY_APPROVAL_1_STAGE_2_ID  = "9e8d7c6b-5a4f-4e3d-9c2b-1a0f9e8d7c6b"
	TEST_DUMMY_APPROVAL_2_ID          = "7b8c9d0e-1f2a-4b3c-8d4e-5f6a7b8c9d0e"
	TEST_DUMMY_APPROVAL_2_PATH        = "/providers/Microsoft.Authorization/roleAssignmentApprovals/" + TEST_DUMMY_APPROVAL_2_ID
	TEST_DUMMY_APPROVAL_REVIEW_REASON = "Trusted user"
)

var ResourceAssignmentRequestsDummyData *ResourceAssignmentRequestListResponse = &ResourceAssignmentRequestListResponse{
	Value: []ResourceAssignmentRequestResponse{
		{
			Id:   "/providers/Microsoft.Authorization/roleAssignmentScheduleRequests/8f1d3c52-6b0e-4a5f-9d8c-1e2a3b4c5d60",
			Name: "8f1d3c52-6b0e-4a5f-9d8c-1e2a3b4c5d60",
			Type: "Microsoft.Authorization/RoleAssignmentScheduleRequests",
			Properties: &ResourceAssignmentValidationProperties{
				PrincipalId:   TEST_DUMMY_REQUESTOR_1_ID,
				RequestType:   "SelfActivate",
				Status:        StatusPendingApproval,
				Justification: "Investigating incident",
				RequestorId:   TEST_DUMMY_REQUESTOR_1_ID,
				ApprovalId:    TEST_DUMMY_APPROVAL_1_PATH,
				CreatedOn:     "2026-12-16T02:00:00Z",
				ScheduleInfo: &ScheduleInfo{
					StartDateTime: "2026-12-16T02:00:00Z",
					Expiration: &ScheduleInfoExpiration{
						Type:     "AfterDuration",
						Duration: "PT8H",
					},
				},
				TicketInfo: &TicketInfo{
					TicketNumber: "INC-1",
					TicketSystem: "Jira",
				},
				ExpandedProperties: &ResourceExpandedProperties{
					Scope: &ResourceExpandedProperty{
						DisplayName: TEST_DUMMY_SUBSCRIPTION_1_NAME,
					},
					RoleDefinition: &ResourceExpandedProperty{
						DisplayName: TEST_DUMMY_ROLE_1_NAME,
					},
					Principal: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_REQUESTOR_1_ID,
						DisplayName: TEST_DUMMY_REQUESTOR_1_NAME,
						Email:       TEST_DUMMY_REQUESTOR_1_EMAIL,
					},
				},
			},
		},
		{
			Id:   "/providers/Microsoft.Authorization/roleAssignmentScheduleRequests/a2b3c4d5-e6f7-4890-a1b2-c3d4e5f60718",
			Name: "a2b3c4d5-e6f7-4890-a1b2-c3d4e5f60718",
			Type: "Microsoft.Authorization/RoleAssignmentScheduleRequests",
			Properties: &ResourceAssignmentValidationProperties{
				PrincipalId:   TEST_DUMMY_PRINCIPAL_ID,
				RequestType:   "SelfActivate",
				Status:        StatusProvisioned,
				Justification: "Investigating incident",
				RequestorId:   TEST_DUMMY_PRINCIPAL_ID,
				CreatedOn:     "2026-12-16T02:00:00Z",
				ScheduleInfo: &ScheduleInfo{
					StartDateTime: "2026-12-16T02:00:00Z",
					Expiration: &ScheduleInfoExpiration{
						Type:     "AfterDuration",
						Duration: "PT8H",
					},
				},
				TicketInfo: &TicketInfo{
					TicketNumber: "INC-1",
					TicketSystem: "Jira",
				},
				ExpandedProperties: &ResourceExpandedProperties{
					Scope: &ResourceExpandedProperty{
						DisplayName: TEST_DUMMY_SUBSCRIPTION_2_NAME,
					},
					RoleDefinition: &ResourceExpandedProperty{
						DisplayName: TEST_DUMMY_ROLE_1_NAME,
					},
					Principal: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_PRINCIPAL_ID,
						DisplayName: TEST_DUMMY_PRINCIPAL_NAME,
						Email:       TEST_DUMMY_PRINCIPAL_EMAIL,
					},
				},
			},
		},
		{
			Id:   "/providers/Microsoft.Authorization/roleAssignmentScheduleRequests/c9d8e7f6-a5b4-4c3d-8e2f-1a0b9c8d7e6f",
			Name: "c9d8e7f6-a5b4-4c3d-8e2f-1a0b9c8d7e6f",
			Type: "Microsoft.Authorization/RoleAssignmentScheduleRequests",
			Properties: &ResourceAssignmentValidationProperties{
				PrincipalId:   TEST_DUMMY_PRINCIPAL_ID,
				RequestType:   "SelfActivate",
				Status:        StatusPendingApproval,
				Justification: "Investigating incident",
				RequestorId:   TEST_DUMMY_PRINCIPAL_ID,
				ApprovalId:    TEST_DUMMY_APPROVAL_2_PATH,
				CreatedOn:     "2026-12-16T02:00:00Z",
				ScheduleInfo: &ScheduleInfo{
					StartDateTime: "2026-12-16T02:00:00Z",
					Expiration: &ScheduleInfoExpiration{
						Type:     "AfterDuration",
						Duration: "PT8H",
					},
				},
				TicketInfo: &TicketInfo{
					TicketNumber: "INC-1",
					TicketSystem: "Jira",
				},
				ExpandedProperties: &ResourceExpandedProperties{
					Scope: &ResourceExpandedProperty{
						DisplayName: TEST_DUMMY_SUBSCRIPTION_3_NAME,
					},
					RoleDefinition: &ResourceExpandedProperty{
						DisplayName: TEST_DUMMY_ROLE_2_NAME,
					},
					Principal: &ResourceExpandedProperty{
						Id:          TEST_DUMMY_PRINCIPAL_ID,
						DisplayName: TEST_DUMMY_PRINCIPAL_NAME,
						Email:       TEST_DUMMY_PRINCIPAL_EMAIL,
					},
				},
			},
		},
	},
}

// An approval whose first stage has already been decided, and whose second stage is
// awaiting a decision from the current user
var RoleAssignmentApprovalStepsDummyData *RoleAssignmentApprovalStepListResponse = &RoleAssignmentApprovalStepListResponse{
	Value: []RoleAssignmentApprovalStep{
		{
			Id:   fmt.Sprintf("/providers/Microsoft.Authorization/roleAssignmentApprovals/%s/stages/%s", TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_APPROVAL_1_STAGE_1_ID),
			Name: TEST_DUMMY_APPROVAL_1_STAGE_1_ID,
			Type: "Microsoft.Authorization/roleAssignmentApprovals/stages",
			Properties: &RoleAssignmentApprovalStepProperties{
				DisplayName:      "Manager Approval Step",
				Status:           "Completed",
				AssignedToMe:     false,
				ReviewResult:     REVIEW_RESULT_APPROVE,
				ReviewedDateTime: "2026-12-16T02:30:00Z",
				Justification:    TEST_DUMMY_APPROVAL_REVIEW_REASON,
				ReviewedBy: &RoleAssignmentApprovalActor{
					PrincipalType:     "user",
					PrincipalId:       TEST_DUMMY_APPROVER_1_ID,
					PrincipalName:     TEST_DUMMY_APPROVER_1_NAME,
					UserPrincipalName: TEST_DUMMY_APPROVER_1_EMAIL,
				},
			},
		},
		{
			Id:   fmt.Sprintf("/providers/Microsoft.Authorization/roleAssignmentApprovals/%s/stages/%s", TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_APPROVAL_1_STAGE_2_ID),
			Name: TEST_DUMMY_APPROVAL_1_STAGE_2_ID,
			Type: "Microsoft.Authorization/roleAssignmentApprovals/stages",
			Properties: &RoleAssignmentApprovalStepProperties{
				DisplayName:  "Vice President Approval Step",
				Status:       APPROVAL_STAGE_STATUS_IN_PROGRESS,
				AssignedToMe: true,
				ReviewResult: REVIEW_RESULT_NOT_REVIEWED,
			},
		},
	},
}

var RoleAssignmentApprovalStepApprovedDummyData *RoleAssignmentApprovalStep = &RoleAssignmentApprovalStep{
	Id:   fmt.Sprintf("/providers/Microsoft.Authorization/roleAssignmentApprovals/%s/stages/%s", TEST_DUMMY_APPROVAL_1_ID, TEST_DUMMY_APPROVAL_1_STAGE_2_ID),
	Name: TEST_DUMMY_APPROVAL_1_STAGE_2_ID,
	Type: "Microsoft.Authorization/roleAssignmentApprovals/stages",
	Properties: &RoleAssignmentApprovalStepProperties{
		DisplayName:      "Vice President Approval Step",
		Status:           "Completed",
		AssignedToMe:     true,
		ReviewResult:     REVIEW_RESULT_APPROVE,
		ReviewedDateTime: "2026-12-16T03:00:00Z",
		Justification:    TEST_DUMMY_APPROVAL_REVIEW_REASON,
		ReviewedBy: &RoleAssignmentApprovalActor{
			PrincipalType:     "user",
			PrincipalId:       TEST_DUMMY_PRINCIPAL_ID,
			PrincipalName:     TEST_DUMMY_PRINCIPAL_NAME,
			UserPrincipalName: TEST_DUMMY_PRINCIPAL_EMAIL,
		},
	},
}
