/*
Copyright © 2026 netr0m <netr0m@pm.me>
*/
package cmd

import (
	"os"

	"log/slog"

	"github.com/netr0m/az-pim-cli/pkg/pim"
	"github.com/spf13/cobra"
)

var denyRequestId string
var denyReason string
var denyDryRun bool

var denyCmd = &cobra.Command{
	Use:     "deny",
	Aliases: []string{"dn", "reject"},
	Short:   "Deny a role activation request awaiting your approval",
}

var denyResourceCmd = &cobra.Command{
	Use:     "resource",
	Aliases: []string{"r", "res", "resource", "resources", "sub", "subs", "subscriptions"},
	Short:   "Deny a resource role activation request awaiting your approval (azure resources)",
	Run: func(cmd *cobra.Command, args []string) {
		// Shares its implementation with 'approve resource', see cmd/approve.go
		reviewResourceAssignmentRequest(pim.REVIEW_RESULT_DENY, denyRequestId, denyReason, denyDryRun)
	},
}

func init() {
	rootCmd.AddCommand(denyCmd)
	denyCmd.AddCommand(denyResourceCmd)

	denyCmd.PersistentFlags().StringVar(&denyRequestId, "id", "", "The id of the request to deny, as listed by 'az-pim-cli requests'")
	denyCmd.PersistentFlags().StringVar(&denyReason, "reason", "", "Reason for denying the request")
	denyCmd.PersistentFlags().BoolVar(&denyDryRun, "dry-run", false, "Display the request that would be denied, without denying it")

	// Azure PIM rejects a decision without a justification ("Must provide justification for approval")
	for _, flagName := range []string{"id", "reason"} {
		if err := denyCmd.MarkPersistentFlagRequired(flagName); err != nil {
			slog.Error(err.Error())
			os.Exit(1)
		}
	}
}
