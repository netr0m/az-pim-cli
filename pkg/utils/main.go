/*
Copyright © 2023 netr0m <netr0m@pm.me>
*/
package utils

import (
	"fmt"
	"log/slog"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/netr0m/az-pim-cli/pkg/common"
	"github.com/netr0m/az-pim-cli/pkg/pim"
)

func PrintEligibleResources(resourceAssignments *pim.ResourceAssignmentResponse) {
	var eligibleResources = make(map[string][]string)

	for _, ras := range resourceAssignments.Value {
		slog.Debug(ras.Debug())
		resourceName := ras.Properties.ExpandedProperties.Scope.DisplayName
		roleName := ras.Properties.ExpandedProperties.RoleDefinition.DisplayName
		if _, ok := eligibleResources[resourceName]; !ok {
			eligibleResources[resourceName] = []string{}
		}
		eligibleResources[resourceName] = append(eligibleResources[resourceName], roleName)
	}

	for sub, rol := range eligibleResources {
		fmt.Printf("== %s ==\n", sub)
		for role := range rol {
			fmt.Printf("\t - %s\n", rol[role])
		}
	}
}

func PrintEligibleGovernanceRoles(governanceRoleAssignments *pim.GovernanceRoleAssignmentResponse) {
	var eligibleGovernanceRoles = make(map[string][]string)

	for _, governanceRoleAssignment := range governanceRoleAssignments.Value {
		slog.Debug(governanceRoleAssignment.Debug())
		governanceRoleName := governanceRoleAssignment.RoleDefinition.Resource.DisplayName
		roleName := governanceRoleAssignment.RoleDefinition.DisplayName
		if _, ok := eligibleGovernanceRoles[governanceRoleName]; !ok {
			eligibleGovernanceRoles[governanceRoleName] = []string{}
		}
		eligibleGovernanceRoles[governanceRoleName] = append(eligibleGovernanceRoles[governanceRoleName], roleName)
	}

	for govRole, rol := range eligibleGovernanceRoles {
		fmt.Printf("== %s ==\n", govRole)
		for role := range rol {
			fmt.Printf("\t - %s\n", rol[role])
		}
	}
}

func GetResourceAssignment(name string, prefix string, role string, eligibleResourceAssignments *pim.ResourceAssignmentResponse) *pim.ResourceAssignment {
	name = strings.ToLower(name)
	prefix = strings.ToLower(prefix)
	role = strings.ToLower(role)
	for _, eligibleResourceAssignment := range eligibleResourceAssignments.Value {
		var match *pim.ResourceAssignment = nil
		resourceName := strings.ToLower(eligibleResourceAssignment.Properties.ExpandedProperties.Scope.DisplayName)

		if len(prefix) != 0 {
			if strings.HasPrefix(resourceName, prefix) {
				match = &eligibleResourceAssignment
			}
		} else if len(name) != 0 {
			if resourceName == name {
				match = &eligibleResourceAssignment
			}
		}

		if match != nil {
			if role == "" {
				return &eligibleResourceAssignment
			}
			if strings.ToLower(eligibleResourceAssignment.Properties.ExpandedProperties.RoleDefinition.DisplayName) == role {
				return &eligibleResourceAssignment
			}
		}
	}

	var _error = common.Error{
		Operation: "GetResourceAssignment",
		Message:   "Unable to find a resource assignment matching the parameters",
		Status:    "404",
	}
	slog.Error(_error.Error())
	os.Exit(1)

	return nil
}

func GetGovernanceRoleAssignment(name string, prefix string, role string, eligibleGovernanceRoleAssignments *pim.GovernanceRoleAssignmentResponse) *pim.GovernanceRoleAssignment {
	name = strings.ToLower(name)
	prefix = strings.ToLower(prefix)
	role = strings.ToLower(role)
	for _, eligibleGovernanceRoleAssignment := range eligibleGovernanceRoleAssignments.Value {
		var match *pim.GovernanceRoleAssignment = nil
		currentGovernanceRoleName := strings.ToLower(eligibleGovernanceRoleAssignment.RoleDefinition.Resource.DisplayName)

		if len(prefix) != 0 {
			if strings.HasPrefix(currentGovernanceRoleName, prefix) {
				match = &eligibleGovernanceRoleAssignment // #nosec G601 false positive with go >= v1.22
			}
		} else if len(name) != 0 {
			if currentGovernanceRoleName == name {
				match = &eligibleGovernanceRoleAssignment // #nosec G601 false positive with go >= v1.22
			}
		}

		if match != nil {
			if role == "" {
				return &eligibleGovernanceRoleAssignment
			}
			if strings.ToLower(eligibleGovernanceRoleAssignment.RoleDefinition.DisplayName) == role {
				return &eligibleGovernanceRoleAssignment
			}
		}
	}

	var _error = common.Error{
		Operation: "GetGovernanceRoleAssignment",
		Message:   "Unable to find a role assignment matching the parameters",
		Status:    "404",
	}
	slog.Error(_error.Error())
	os.Exit(1)

	return nil
}

// ExpandedDisplayName returns the display name of an expanded property, which the API omits for
// some requests
func ExpandedDisplayName(property *pim.ResourceExpandedProperty) string {
	if property == nil {
		return ""
	}
	return property.DisplayName
}

// RequestExpandedProperties returns the expanded properties of a request, falling back to an empty
// set so that callers can read the individual properties without nil checks of their own
func RequestExpandedProperties(request *pim.ResourceAssignmentRequestResponse) *pim.ResourceExpandedProperties {
	if request.Properties == nil || request.Properties.ExpandedProperties == nil {
		return &pim.ResourceExpandedProperties{}
	}
	return request.Properties.ExpandedProperties
}

// FilterResourceAssignmentRequests returns the requests matching the given (case-insensitive) filters.
// Empty filters match everything. If pendingOnly is set, only requests in a pending state are returned.
func FilterResourceAssignmentRequests(name string, prefix string, role string, requestor string, pendingOnly bool, resourceAssignmentRequests *pim.ResourceAssignmentRequestListResponse) []pim.ResourceAssignmentRequestResponse {
	name = strings.ToLower(name)
	prefix = strings.ToLower(prefix)
	role = strings.ToLower(role)
	requestor = strings.ToLower(requestor)

	matches := []pim.ResourceAssignmentRequestResponse{}
	for _, request := range resourceAssignmentRequests.Value {
		if request.Properties == nil {
			continue
		}
		if pendingOnly && !pim.IsResourceAssignmentRequestPending(&request) {
			continue
		}
		expanded := RequestExpandedProperties(&request)
		resourceName := strings.ToLower(ExpandedDisplayName(expanded.Scope))
		if name != "" && resourceName != name {
			continue
		}
		if prefix != "" && !strings.HasPrefix(resourceName, prefix) {
			continue
		}
		if role != "" && strings.ToLower(ExpandedDisplayName(expanded.RoleDefinition)) != role {
			continue
		}
		if requestor != "" {
			principalName := strings.ToLower(ExpandedDisplayName(expanded.Principal))
			principalEmail := ""
			if expanded.Principal != nil {
				principalEmail = strings.ToLower(expanded.Principal.Email)
			}
			if !strings.Contains(principalName, requestor) && !strings.Contains(principalEmail, requestor) {
				continue
			}
		}
		matches = append(matches, request)
	}

	return matches
}

func PrintResourceAssignmentRequests(resourceAssignmentRequests []pim.ResourceAssignmentRequestResponse) {
	if len(resourceAssignmentRequests) == 0 {
		fmt.Println("No matching requests found")
		return
	}

	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	_, _ = fmt.Fprintln(tw, "ID\tSTATUS\tREQUESTOR\tRESOURCE\tROLE\tSTART\tDURATION\tREASON\tTICKET\tCREATED")
	for _, request := range resourceAssignmentRequests {
		slog.Debug(request.Debug())
		props := request.Properties
		expanded := RequestExpandedProperties(&request)

		requestorName := ExpandedDisplayName(expanded.Principal)
		if expanded.Principal != nil && expanded.Principal.Email != "" {
			requestorName = fmt.Sprintf("%s <%s>", requestorName, expanded.Principal.Email)
		}

		start, duration := "", ""
		if props.ScheduleInfo != nil {
			if props.ScheduleInfo.StartDateTime != nil {
				start = fmt.Sprintf("%v", props.ScheduleInfo.StartDateTime)
			}
			if props.ScheduleInfo.Expiration != nil {
				duration = props.ScheduleInfo.Expiration.Duration
			}
		}

		ticket := ""
		if props.TicketInfo != nil {
			ticket = strings.TrimSpace(fmt.Sprintf("%s %s", props.TicketInfo.TicketSystem, props.TicketInfo.TicketNumber))
		}

		_, _ = fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\t%s\n",
			request.Name,
			props.Status,
			requestorName,
			ExpandedDisplayName(expanded.Scope),
			ExpandedDisplayName(expanded.RoleDefinition),
			start,
			duration,
			props.Justification,
			ticket,
			props.CreatedOn,
		)
	}
	_ = tw.Flush()
}

// GetResourceAssignmentRequest returns the request whose id matches the given one (case-insensitively).
// The id is the one listed in the 'ID' column of 'az-pim-cli requests resource'.
func GetResourceAssignmentRequest(id string, resourceAssignmentRequests *pim.ResourceAssignmentRequestListResponse) *pim.ResourceAssignmentRequestResponse {
	for _, request := range resourceAssignmentRequests.Value {
		if request.Properties == nil {
			continue
		}
		if strings.EqualFold(request.Name, id) {
			return &request
		}
	}

	var _error = common.Error{
		Operation: "GetResourceAssignmentRequest",
		Message:   fmt.Sprintf("Unable to find a role assignment request with the id %q awaiting your approval", id),
		Status:    "404",
	}
	slog.Error(_error.Error())
	os.Exit(1)

	return nil
}

// GetReviewableApprovalStep returns the approval stage that is assigned to the current user and still
// awaiting a decision. Requests may have several stages, but only one is actionable at a time.
func GetReviewableApprovalStep(approvalSteps *pim.RoleAssignmentApprovalStepListResponse) *pim.RoleAssignmentApprovalStep {
	for _, approvalStep := range approvalSteps.Value {
		slog.Debug(approvalStep.Debug())
		if approvalStep.Properties == nil {
			continue
		}
		if approvalStep.Properties.AssignedToMe && approvalStep.Properties.Status == pim.APPROVAL_STAGE_STATUS_IN_PROGRESS {
			return &approvalStep
		}
	}

	var _error = common.Error{
		Operation: "GetReviewableApprovalStep",
		Message:   "Unable to find an approval stage assigned to you that is still awaiting a decision",
		Status:    "404",
	}
	slog.Error(_error.Error())
	os.Exit(1)

	return nil
}
