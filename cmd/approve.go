/*
Copyright © 2026 netr0m <netr0m@pm.me>
*/
package cmd

import (
	"os"

	"log/slog"

	"github.com/netr0m/az-pim-cli/pkg/pim"
	"github.com/netr0m/az-pim-cli/pkg/utils"
	"github.com/spf13/cobra"
)

var approveRequestId string
var approveReason string
var approveDryRun bool

var approveCmd = &cobra.Command{
	Use:     "approve",
	Aliases: []string{"ap", "app"},
	Short:   "Approve a role activation request awaiting your approval",
}

// reviewResourceAssignmentRequest records an approve/deny decision on an azure resource role
// activation request. Shared by the 'approve resource' and 'deny resource' commands.
func reviewResourceAssignmentRequest(reviewResult string, requestId string, reason string, dryRun bool) {
	token := pim.GetAccessToken(AzureClientInstance.ARMBaseURL, AzureClientInstance)

	resourceAssignmentRequests := pim.GetResourceAssignmentRequests(pim.REQUEST_FILTER_AS_APPROVER, token, AzureClientInstance)
	resourceAssignmentRequest := utils.GetResourceAssignmentRequest(requestId, resourceAssignmentRequests)

	if !pim.IsResourceAssignmentRequestPending(resourceAssignmentRequest) {
		slog.Error(
			"The role assignment request is not awaiting a decision",
			"id", resourceAssignmentRequest.Name,
			"status", resourceAssignmentRequest.Properties.Status,
		)
		os.Exit(1)
	}

	approvalId := resourceAssignmentRequest.Properties.ApprovalId
	if approvalId == "" {
		slog.Error(
			"The role assignment request does not have an approval attached to it",
			"id", resourceAssignmentRequest.Name,
			"status", resourceAssignmentRequest.Properties.Status,
		)
		os.Exit(1)
	}

	// Azure PIM rejects a decision without a justification, so fall back to the one the
	// requestor gave for the activation
	if reason == "" {
		reason = resourceAssignmentRequest.Properties.Justification
	}
	if reason == "" {
		slog.Error(
			"A reason is required, and the request has none to fall back on. Pass '--reason'",
			"id", resourceAssignmentRequest.Name,
		)
		os.Exit(1)
	}

	approvalSteps := pim.GetRoleAssignmentApprovalSteps(approvalId, token, AzureClientInstance)
	approvalStep := utils.GetReviewableApprovalStep(approvalSteps)

	expandedProperties := utils.RequestExpandedProperties(resourceAssignmentRequest)
	slog.Info(
		"Recording decision",
		"decision", reviewResult,
		"id", resourceAssignmentRequest.Name,
		"requestor", utils.ExpandedDisplayName(expandedProperties.Principal),
		"role", utils.ExpandedDisplayName(expandedProperties.RoleDefinition),
		"scope", utils.ExpandedDisplayName(expandedProperties.Scope),
		"requestReason", resourceAssignmentRequest.Properties.Justification,
		"reason", reason,
		"cloud", azureEnv,
	)

	if dryRun {
		slog.Warn("Skipping decision due to '--dry-run'")
		os.Exit(0)
	}

	review := pim.CreateRoleAssignmentApprovalStepReview(reviewResult, reason)
	reviewResponse := pim.ReviewRoleAssignmentApprovalStep(approvalId, approvalStep.Name, review, token, AzureClientInstance)
	slog.Debug(reviewResponse.Debug())

	// Azure PIM replies with '204 No Content' once the decision is recorded, so the resulting
	// approval stage is only known when the API does return it
	if reviewResponse.Properties != nil {
		slog.Info(
			"Decision recorded",
			"id", resourceAssignmentRequest.Name,
			"decision", reviewResponse.Properties.ReviewResult,
			"status", reviewResponse.Properties.Status,
		)
		return
	}
	slog.Info(
		"Decision recorded",
		"id", resourceAssignmentRequest.Name,
		"decision", reviewResult,
	)
}

var approveResourceCmd = &cobra.Command{
	Use:     "resource",
	Aliases: []string{"r", "res", "resource", "resources", "sub", "subs", "subscriptions"},
	Short:   "Approve a resource role activation request awaiting your approval (azure resources)",
	Run: func(cmd *cobra.Command, args []string) {
		reviewResourceAssignmentRequest(pim.REVIEW_RESULT_APPROVE, approveRequestId, approveReason, approveDryRun)
	},
}

func init() {
	rootCmd.AddCommand(approveCmd)
	approveCmd.AddCommand(approveResourceCmd)

	approveCmd.PersistentFlags().StringVar(&approveRequestId, "id", "", "The id of the request to approve, as listed by 'az-pim-cli requests'")
	approveCmd.PersistentFlags().StringVar(&approveReason, "reason", "", "Reason for approving the request (defaults to the reason given by the requestor)")
	approveCmd.PersistentFlags().BoolVar(&approveDryRun, "dry-run", false, "Display the request that would be approved, without approving it")

	if err := approveCmd.MarkPersistentFlagRequired("id"); err != nil {
		slog.Error(err.Error())
		os.Exit(1)
	}
}
