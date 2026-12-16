/*
Copyright © 2024 netr0m <netr0m@pm.me>
*/
package pim

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"time"

	"github.com/netr0m/az-pim-cli/pkg/common"
)

func IsResourceAssignmentRequestFailed(requestResponse *ResourceAssignmentRequestResponse) bool {
	switch requestResponse.Properties.Status {
	case StatusAdminDenied, StatusCanceled, StatusDenied, StatusFailed, StatusFailedAsResourceIsLocked, StatusInvalid, StatusRevoked, StatusTimedOut:
		return true
	}
	return false
}

func IsGovernanceRoleAssignmentRequestFailed(requestResponse *GovernanceRoleAssignmentRequestResponse) bool {
	switch requestResponse.Status {
	case StatusAdminDenied, StatusCanceled, StatusDenied, StatusFailed, StatusFailedAsResourceIsLocked, StatusInvalid, StatusRevoked, StatusTimedOut:
		return true
	}
	return false
}

func IsResourceAssignmentRequestPending(requestResponse *ResourceAssignmentRequestResponse) bool {
	switch requestResponse.Properties.Status {
	case StatusPendingAdminDecision, StatusPendingApproval, StatusPendingApprovalProvisioning, StatusPendingEvaluation, StatusPendingExternalProvisioning, StatusPendingProvisioning, StatusPendingRevocation, StatusPendingScheduleCreation:
		return true
	}
	return false
}

func IsGovernanceRoleAssignmentRequestPending(requestResponse *GovernanceRoleAssignmentRequestResponse) bool {
	switch requestResponse.Status {
	case StatusPendingAdminDecision, StatusPendingApproval, StatusPendingApprovalProvisioning, StatusPendingEvaluation, StatusPendingExternalProvisioning, StatusPendingProvisioning, StatusPendingRevocation, StatusPendingScheduleCreation:
		return true
	}
	return false
}

func IsResourceAssignmentRequestOK(requestResponse *ResourceAssignmentRequestResponse) bool {
	switch requestResponse.Properties.Status {
	case StatusAccepted, StatusAdminApproved, StatusGranted, StatusProvisioned, StatusProvisioningStarted, StatusScheduleCreated:
		return true
	}
	return false
}

func IsGovernanceRoleAssignmentRequestOK(requestResponse *GovernanceRoleAssignmentRequestResponse) bool {
	switch requestResponse.Status {
	case StatusAccepted, StatusAdminApproved, StatusGranted, StatusProvisioned, StatusProvisioningStarted, StatusScheduleCreated:
		return true
	}
	return false
}

func IsGovernanceRoleType(roleType string) bool {
	switch roleType {
	case ROLE_TYPE_AAD_GROUPS, ROLE_TYPE_ENTRA_ROLES:
		return true
	}
	return false
}

func (response *ResourceAssignmentRequestResponse) CheckResourceAssignmentResult(request *ResourceAssignmentRequestRequest) bool {
	if IsResourceAssignmentRequestFailed(response) {
		_error := common.Error{
			Operation: "CheckResourceAssignmentResult",
			Message:   "The role assignment validation failed",
			Status:    response.Properties.Status,
			Request:   request,
			Response:  response,
		}
		slog.Error(_error.Error())
		slog.Debug(_error.Debug())
		return false
	}
	if IsResourceAssignmentRequestOK(response) {
		slog.Info("The role assignment request was successful", "status", response.Properties.Status)
		return true
	}
	if IsResourceAssignmentRequestPending(response) {
		slog.Warn("The role assignment request is pending", "status", response.Properties.Status)
		return true
	}

	return false
}

func (response *GovernanceRoleAssignmentRequestResponse) CheckGovernanceRoleAssignmentResult(request *GovernanceRoleAssignmentRequest) bool {
	if IsGovernanceRoleAssignmentRequestFailed(response) {
		_error := common.Error{
			Operation: "CheckGovernanceRoleAssignmentResult",
			Message:   "The role assignment validation failed",
			Status:    response.Status,
			Request:   request,
			Response:  response,
		}
		slog.Error(_error.Error())
		slog.Debug(_error.Debug())
		return false
	}
	if IsGovernanceRoleAssignmentRequestOK(response) {
		slog.Info("The role assignment request was successful", "status", response.Status)
		return true
	}
	if IsGovernanceRoleAssignmentRequestPending(response) {
		slog.Warn("The role assignment request is pending", "status", response.Status)
		return true
	}

	return false
}

func parseDate(dateStr string) (time.Time, error) {
	dateLayout := "02/01/2006" // DD/MM/YYYY
	d, err := time.Parse(dateLayout, dateStr)
	if err != nil {
		return d, err
	}
	return time.Date(d.Year(), d.Month(), d.Day(), 0, 0, 0, 0, time.Local), nil
}

func parseTime(timeStr string) (time.Time, error) {
	timeLayout := "15:04" // HH:MM
	return time.Parse(timeLayout, timeStr)
}

func parseDateTime(dateStr string, timeStr string) (string, *common.Error) {
	_error := &common.Error{
		Operation: "parseDateTime",
	}
	var d time.Time
	if dateStr == "" {
		// Get the current date, remove time info
		now := time.Now().Local()
		d = time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	} else {
		_d, err := parseDate(dateStr)
		if err != nil {
			_error.Message = "Unable to parse the date"
			_error.Err = err
			return "", _error
		}
		d = _d
	}
	if timeStr != "" {
		t, err := parseTime(timeStr)
		if err != nil {
			_error.Message = "Unable to parse the time"
			_error.Err = err
			return "", _error
		}
		d = d.Add(time.Hour*time.Duration(t.Hour()) + time.Minute*time.Duration(t.Minute()))
	}

	// format is the same as 'time.RFC3339', except for the timezone part.
	// must be customized due to inconsistencies in behavior when TZ environment variable is missing
	formatted := d.Format("2006-01-02T15:04:05-07:00")
	return formatted, nil
}

func CreateResourceAssignmentScheduleInfo(duration int, startDate string, startTime string) *ScheduleInfo {
	var scheduleStart interface{}
	if (startDate != "") || (startTime != "") {
		startDateTime, err := parseDateTime(startDate, startTime)
		if err != nil {
			slog.Error(err.Error())
			slog.Debug(err.Debug())
			os.Exit(1)
		}
		scheduleStart = startDateTime
	}

	return &ScheduleInfo{
		StartDateTime: scheduleStart,
		Expiration: &ScheduleInfoExpiration{
			Type:     "AfterDuration",
			Duration: fmt.Sprintf("PT%dM", duration),
		},
	}
}

func CreateResourceAssignmentRequest(subjectId string, resourceAssignment *ResourceAssignment, duration int, startDate string, startTime string, reason string, ticketSystem string, ticketNumber string) (string, *ResourceAssignmentRequestRequest) {
	return CreateResourceAssignmentRequestWithScope(subjectId, resourceAssignment, "", duration, startDate, startTime, reason, ticketSystem, ticketNumber)
}

func CreateResourceAssignmentRequestWithScope(subjectId string, resourceAssignment *ResourceAssignment, scope string, duration int, startDate string, startTime string, reason string, ticketSystem string, ticketNumber string) (string, *ResourceAssignmentRequestRequest) {
	scheduleInfo := CreateResourceAssignmentScheduleInfo(duration, startDate, startTime)
	resourceAssignmentRequest := &ResourceAssignmentRequestRequest{
		Properties: ResourceAssignmentRequestProperties{
			PrincipalId:                     subjectId,
			RoleDefinitionId:                resourceAssignment.Properties.ExpandedProperties.RoleDefinition.Id,
			RequestType:                     "SelfActivate",
			LinkedRoleEligibilityScheduleId: resourceAssignment.Properties.RoleEligibilityScheduleId,
			Justification:                   reason,
			ScheduleInfo:                    scheduleInfo,
			TicketInfo:                      &TicketInfo{TicketNumber: ticketNumber, TicketSystem: ticketSystem},
			IsValidationOnly:                false,
			IsActivativation:                true,
		},
	}
	if scope == "" {
		scope = resourceAssignment.Properties.ExpandedProperties.Scope.Id
	}

	return scope, resourceAssignmentRequest
}

// NormalizeResourceId returns the bare id of a resource, given either a bare id or a full
// resource path. The 'approvalId' of a role assignment request is returned as a path
// ("/providers/Microsoft.Authorization/roleAssignmentApprovals/{id}"), whereas the approval
// endpoints address an approval by its bare id.
func NormalizeResourceId(resourceId string) string {
	return resourceId[strings.LastIndex(resourceId, "/")+1:]
}

// CreateRoleAssignmentApprovalStepReview builds the payload recording an approve/deny decision,
// where reviewResult is one of REVIEW_RESULT_APPROVE or REVIEW_RESULT_DENY
func CreateRoleAssignmentApprovalStepReview(reviewResult string, reason string) *RoleAssignmentApprovalStepReviewRequest {
	return &RoleAssignmentApprovalStepReviewRequest{
		Properties: RoleAssignmentApprovalStepReviewProperties{
			ReviewResult:  reviewResult,
			Justification: reason,
		},
	}
}

func CreateGovernanceRoleAssignmentScheduleInfo(duration int, startDate string, startTime string) *ScheduleInfo {
	scheduleStart := time.Now().Local().Format("2006-01-02T15:04:05-07:00")
	if (startDate != "") || (startTime != "") {
		startDateTime, err := parseDateTime(startDate, startTime)
		if err != nil {
			slog.Error(err.Error())
			slog.Debug(err.Debug())
			os.Exit(1)
		}
		scheduleStart = startDateTime
	}

	return &ScheduleInfo{
		StartDateTime: scheduleStart,
		Expiration: &ScheduleInfoExpiration{
			Type:     "afterDuration",
			Duration: fmt.Sprintf("PT%dM", duration),
		},
	}
}

func CreateGovernanceRoleAssignmentRequest(subjectId string, roleType string, governanceRoleAssignment *GovernanceRoleAssignment, duration int, startDate string, startTime string, reason string, ticketSystem string, ticketNumber string) (string, *GovernanceRoleAssignmentRequest) {
	if !IsGovernanceRoleType(roleType) {
		_error := common.Error{
			Operation: "CreateGovernanceRoleAssignmentRequest",
			Message:   "Invalid role type specified.",
		}
		slog.Error(_error.Error())
		os.Exit(1)
	}

	governanceRoleAssignmentRequest := &GovernanceRoleAssignmentRequest{
		Action:           "selfActivate",
		PrincipalId:      subjectId,
		Justification:    reason,
		ScheduleInfo:     CreateGovernanceRoleAssignmentScheduleInfo(duration, startDate, startTime),
		TicketInfo:       &TicketInfo{TicketNumber: ticketNumber, TicketSystem: ticketSystem},
		IsValidationOnly: false,
	}

	switch roleType {
	case ROLE_TYPE_ENTRA_ROLES:
		governanceRoleAssignmentRequest.RoleDefinitionId = governanceRoleAssignment.RoleDefinitionId
		governanceRoleAssignmentRequest.DirectoryScopeId = governanceRoleAssignment.ResourceId
	case ROLE_TYPE_AAD_GROUPS:
		governanceRoleAssignmentRequest.GroupId = governanceRoleAssignment.ResourceId
		governanceRoleAssignmentRequest.AccessId = governanceRoleAssignment.AccessId
	}

	return roleType, governanceRoleAssignmentRequest
}

func capitalize(s string) string {
	if s == "" {
		return s
	}
	return strings.ToUpper(s[:1]) + s[1:]
}

func (instance graphRoleEligibilityScheduleInstance) toGovernanceRoleAssignment(subjectId string) GovernanceRoleAssignment {
	roleName := instance.RoleDefinitionId
	if instance.RoleDefinition != nil {
		roleName = instance.RoleDefinition.DisplayName
	}

	assignment := GovernanceRoleAssignment{
		Id:               instance.Id,
		ResourceId:       instance.DirectoryScopeId,
		RoleDefinitionId: instance.RoleDefinitionId,
		SubjectId:        subjectId,
		AssignmentState:  "Eligible",
		RoleDefinition: &GovernanceRoleDefinition{
			Id:          instance.RoleDefinitionId,
			DisplayName: roleName,
			Resource: &GovernanceRoleResource{
				Id:          instance.RoleDefinitionId,
				Type:        "role",
				DisplayName: roleName,
			},
		},
	}
	if instance.Principal != nil {
		assignment.Subject = &GovernanceRoleAssignmentSubject{
			Id:          instance.Principal.Id,
			DisplayName: instance.Principal.DisplayName,
		}
	}

	return assignment
}

func (instance graphGroupEligibilityScheduleInstance) toGovernanceRoleAssignment(subjectId string) GovernanceRoleAssignment {
	groupName := instance.GroupId
	if instance.Group != nil {
		groupName = instance.Group.DisplayName
	}
	accessName := capitalize(instance.AccessId)

	assignment := GovernanceRoleAssignment{
		Id:              instance.Id,
		ResourceId:      instance.GroupId,
		AccessId:        instance.AccessId,
		SubjectId:       subjectId,
		AssignmentState: "Eligible",
		RoleDefinition: &GovernanceRoleDefinition{
			Id:          instance.AccessId,
			DisplayName: accessName,
			Resource: &GovernanceRoleResource{
				Id:          instance.GroupId,
				Type:        "group",
				DisplayName: groupName,
			},
		},
	}
	if instance.Principal != nil {
		assignment.Subject = &GovernanceRoleAssignmentSubject{
			Id:          instance.Principal.Id,
			DisplayName: instance.Principal.DisplayName,
		}
	}

	return assignment
}

func (resourceAssignment *ResourceAssignment) Debug() string {
	var debugLines []string

	debugLines = append(debugLines, fmt.Sprintf("ID: %s", resourceAssignment.Id))
	if resourceAssignment.Properties != nil {
		if resourceAssignment.Properties.ExpandedProperties != nil {
			debugLines = append(debugLines, fmt.Sprintf("\tScopeID: %s", resourceAssignment.Properties.ExpandedProperties.Scope.Id))
			if resourceAssignment.Properties.ExpandedProperties.Principal != nil {
				debugLines = append(debugLines, fmt.Sprintf("\tPrincipal: %s", resourceAssignment.Properties.ExpandedProperties.Principal.DisplayName))
			}
			if resourceAssignment.Properties.ExpandedProperties.RoleDefinition != nil {
				debugLines = append(debugLines, fmt.Sprintf("\tRoleDefinition: %s", resourceAssignment.Properties.ExpandedProperties.RoleDefinition.DisplayName))
			}
		}
		debugLines = append(debugLines, fmt.Sprintf("\tRoleDefinitionId: %s", resourceAssignment.Properties.RoleDefinitionId))
		debugLines = append(debugLines, fmt.Sprintf("\tPrincipalID: %s", resourceAssignment.Properties.PrincipalId))
		debugLines = append(debugLines, fmt.Sprintf("\tStatus: %s", resourceAssignment.Properties.Status))
	}

	return strings.Join(debugLines, "\n")
}

func (resourceAssignmentRequest *ResourceAssignmentRequestResponse) Debug() string {
	var debugLines []string

	debugLines = append(debugLines, fmt.Sprintf("ID: %s", resourceAssignmentRequest.Id))
	if resourceAssignmentRequest.Properties != nil {
		if resourceAssignmentRequest.Properties.ExpandedProperties != nil {
			if resourceAssignmentRequest.Properties.ExpandedProperties.Scope != nil {
				debugLines = append(debugLines, fmt.Sprintf("\tScopeID: %s", resourceAssignmentRequest.Properties.ExpandedProperties.Scope.Id))
			}
			if resourceAssignmentRequest.Properties.ExpandedProperties.Principal != nil {
				debugLines = append(debugLines, fmt.Sprintf("\tPrincipal: %s", resourceAssignmentRequest.Properties.ExpandedProperties.Principal.DisplayName))
			}
			if resourceAssignmentRequest.Properties.ExpandedProperties.RoleDefinition != nil {
				debugLines = append(debugLines, fmt.Sprintf("\tRoleDefinition: %s", resourceAssignmentRequest.Properties.ExpandedProperties.RoleDefinition.DisplayName))
			}
		}
		debugLines = append(debugLines, fmt.Sprintf("\tRoleDefinitionId: %s", resourceAssignmentRequest.Properties.RoleDefinitionId))
		debugLines = append(debugLines, fmt.Sprintf("\tPrincipalID: %s", resourceAssignmentRequest.Properties.PrincipalId))
		debugLines = append(debugLines, fmt.Sprintf("\tRequestorID: %s", resourceAssignmentRequest.Properties.RequestorId))
		debugLines = append(debugLines, fmt.Sprintf("\tApprovalID: %s", resourceAssignmentRequest.Properties.ApprovalId))
		debugLines = append(debugLines, fmt.Sprintf("\tStatus: %s", resourceAssignmentRequest.Properties.Status))
	}

	return strings.Join(debugLines, "\n")
}

func (approvalStep *RoleAssignmentApprovalStep) Debug() string {
	var debugLines []string

	debugLines = append(debugLines, fmt.Sprintf("ID: %s", approvalStep.Id))
	if approvalStep.Properties != nil {
		debugLines = append(debugLines, fmt.Sprintf("\tDisplayName: %s", approvalStep.Properties.DisplayName))
		debugLines = append(debugLines, fmt.Sprintf("\tStatus: %s", approvalStep.Properties.Status))
		debugLines = append(debugLines, fmt.Sprintf("\tAssignedToMe: %t", approvalStep.Properties.AssignedToMe))
		debugLines = append(debugLines, fmt.Sprintf("\tReviewResult: %s", approvalStep.Properties.ReviewResult))
		debugLines = append(debugLines, fmt.Sprintf("\tJustification: %s", approvalStep.Properties.Justification))
		if approvalStep.Properties.ReviewedBy != nil {
			debugLines = append(debugLines, fmt.Sprintf("\tReviewedBy: %s", approvalStep.Properties.ReviewedBy.PrincipalName))
			debugLines = append(debugLines, fmt.Sprintf("\tReviewedDateTime: %s", approvalStep.Properties.ReviewedDateTime))
		}
	}

	return strings.Join(debugLines, "\n")
}

func (roleAssignment *GovernanceRoleAssignment) Debug() string {
	var debugLines []string

	debugLines = append(debugLines, fmt.Sprintf("ID: %s", roleAssignment.Id))
	debugLines = append(debugLines, fmt.Sprintf("\tResourceID: %s", roleAssignment.ResourceId))
	debugLines = append(debugLines, fmt.Sprintf("\tRoleDefinitionId: %s", roleAssignment.RoleDefinitionId))
	debugLines = append(debugLines, fmt.Sprintf("\tSubjectId: %s", roleAssignment.SubjectId))
	debugLines = append(debugLines, fmt.Sprintf("\tAssignmentState: %s", roleAssignment.AssignmentState))
	debugLines = append(debugLines, fmt.Sprintf("\tStatus: %s", roleAssignment.Status))
	if roleAssignment.Subject != nil {
		debugLines = append(debugLines, fmt.Sprintf("\tSubject: %s", roleAssignment.Subject.DisplayName))
	}
	if roleAssignment.RoleDefinition != nil {
		debugLines = append(debugLines, fmt.Sprintf("\tRoleDefinition: %s", roleAssignment.RoleDefinition.DisplayName))
	}

	return strings.Join(debugLines, "\n")
}
