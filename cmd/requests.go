/*
Copyright © 2026 netr0m <netr0m@pm.me>
*/
package cmd

import (
	"fmt"
	"os"

	"github.com/netr0m/az-pim-cli/pkg/pim"
	"github.com/netr0m/az-pim-cli/pkg/utils"
	"github.com/spf13/cobra"
)

var requestsName string
var requestsPrefix string
var requestsRole string
var requestsRequestor string
var requestsMine bool
var requestsStatus string

var requestsCmd = &cobra.Command{
	Use:     "requests",
	Aliases: []string{"req", "request"},
	Short:   "Query Azure PIM for role activation requests awaiting your approval",
}

func requireValidRequestStatus() {
	if requestsStatus != pim.REQUEST_STATUS_PENDING && requestsStatus != pim.REQUEST_STATUS_ALL {
		fmt.Printf("Invalid value for --status: %q (allowed: pending, all)\n", requestsStatus)
		os.Exit(1)
	}
}

var requestsResourceCmd = &cobra.Command{
	Use:     "resource",
	Aliases: []string{"r", "res", "resource", "resources", "sub", "subs", "subscriptions"},
	Short:   "Query Azure PIM for resource role activation requests awaiting your approval (azure resources)",
	Run: func(cmd *cobra.Command, args []string) {
		requireValidRequestStatus()
		token := pim.GetAccessToken(AzureClientInstance.ARMBaseURL, AzureClientInstance)

		filter := pim.REQUEST_FILTER_AS_APPROVER
		if requestsMine {
			filter = pim.REQUEST_FILTER_AS_TARGET
		}
		resourceAssignmentRequests := pim.GetResourceAssignmentRequests(filter, token, AzureClientInstance)
		matches := utils.FilterResourceAssignmentRequests(requestsName, requestsPrefix, requestsRole, requestsRequestor, requestsStatus == pim.REQUEST_STATUS_PENDING, resourceAssignmentRequests)
		utils.PrintResourceAssignmentRequests(matches)
	},
}

func init() {
	rootCmd.AddCommand(requestsCmd)
	requestsCmd.AddCommand(requestsResourceCmd)

	requestsCmd.PersistentFlags().StringVarP(&requestsName, "name", "n", "", "Filter by the name of the resource")
	requestsCmd.PersistentFlags().StringVarP(&requestsPrefix, "prefix", "p", "", "Filter by the name prefix of the resource (e.g. 'S399'). Alternative to 'name'.")
	requestsCmd.PersistentFlags().StringVarP(&requestsRole, "role", "r", "", "Filter by role name (e.g. 'Owner')")
	requestsCmd.PersistentFlags().StringVarP(&requestsRequestor, "requestor", "u", "", "Filter by requestor display name or email (partial match)")
	requestsCmd.PersistentFlags().BoolVar(&requestsMine, "mine", false, "List your own requests instead of requests awaiting your approval")
	requestsCmd.PersistentFlags().StringVar(&requestsStatus, "status", pim.REQUEST_STATUS_PENDING, "Which requests to list ('pending', 'all')")

	requestsCmd.MarkFlagsMutuallyExclusive("name", "prefix")
}
