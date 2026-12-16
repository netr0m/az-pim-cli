# Azure PIM CLI
*Azure Privileged Identity Management Command Line Interface*

[![Go Reference](https://pkg.go.dev/badge/github.com/netr0m/az-pim-cli.svg)](https://pkg.go.dev/github.com/netr0m/az-pim-cli)

`az-pim-cli` eases the process of listing and activating Azure PIM roles by allowing activation via the command line.
It currently supports ['azure resources'](#azure-resources), ['groups'](#groups), and ['entra roles'](#entra-roles)

Authentication differs by resource type:
- **Azure resources** authenticate via your existing `az login` session (`azure.identity`'s `AzureCLICredential`).
- **Entra roles and groups** authenticate with a Microsoft Entra app registration (browser or device code sign-in) - see [Prerequisites](#prerequisites). You'll need to provide your own Entra app registration to use with this tool. See [Azure/azure-cli#22775](https://github.com/Azure/azure-cli/issues/22775) for background.

## Install
### Install with `go install`
```bash
$ go install github.com/netr0m/az-pim-cli@latest
```

### Clone and build yourself
```bash
# Clone the git repo
$ git clone https://github.com/netr0m/az-pim-cli.git

# Navigate into the repo directory and build
$ cd az-pim-cli
$ go build

# Move the az-pim-cli binary into your path
$ mv ./az-pim-cli /usr/local/bin
```

## Configuration
In addition to supporting environment variables and command line arguments, the script also supports certain config parameters stored in a file. By default, the script will try to look for a YAML config file at `$HOME/.az-pim-cli.yaml`, but you may also override the config file to use by supplying the `--config` flag.
See [Configuration options](#configuration-options) for more details

### Prerequisites

#### Azure resources
This tool depends on [`az-cli`](https://learn.microsoft.com/en-us/cli/azure/) for authentication. Please ensure that you've authenticated with your Azure tenant by running the command `az login`. A new browser window will open, asking you to authenticate. This should only be necessary to do once.

#### Entra roles and groups
`az-pim-cli` is an open-source tool and does not provide an app registration. To list/activate Entra roles or groups, you'll need to register an app of your own. Follow the steps under [Creating the `az-pim-cli` app registration in Azure](#creating-the-az-pim-cli-app-registration-in-azure) to get started.

The first `list`/`activate` call for roles or groups opens a sign-in in your browser; a token is then cached locally, so this is only needed again once it expires.

##### Sign-in method
By default, sign-in opens your system browser (`--auth-method browser`). Use `--auth-method devicecode` on machines without a local browser (e.g. over SSH).

##### Switching accounts
`az-pim-cli login` clears the cached token and runs a fresh sign-in, so you can switch which Entra account the Entra role and Entra group commands use.

`az-pim-cli logout` clears the cached token, effectively logging you out.

##### US Gov / China Cloud
`--cloud usgov`/`--cloud china` (see [Configuration options](#configuration-options)) route Entra role/group sign-in through the matching national-cloud authority (`login.microsoftonline.us`/`login.partner.microsoftonline.cn`) and Graph endpoint (`graph.microsoft.us`/`microsoftgraph.chinacloudapi.cn`).

> :warning: The Graph API calls (list/activate) are unverified - I don't have a US Gov or China tenant to test against. Please open an issue if you hit problems.

## Usage

```bash
$ az-pim-cli --help
az-pim-cli is a utility that allows the user to list and activate eligible role assignments
        from Azure Entra ID Privileged Identity Management (PIM) directly from the command line.

Usage:
  az-pim-cli [command]

Available Commands:
  activate    Send a request to Azure PIM to activate a role assignment
  approve     Approve a role activation request awaiting your approval
  completion  Generate the autocompletion script for the specified shell
  deny        Deny a role activation request awaiting your approval
  help        Help about any command
  list        Query Azure PIM for eligible role assignments
  login       Sign in for the Entra roles/groups commands, replacing any cached account
  logout      Clear the cached sign-in used for the Entra roles/groups commands
  requests    Query Azure PIM for role activation requests awaiting your approval
  version     Display the version of az-pim-cli

Flags:
      --auth-method string   Sign-in method for Entra role/group commands ('browser', 'devicecode') (default "browser")
      --client-id string     Client ID of your own app registration, required for Entra role/group commands (see README)
      --cloud string         Which Azure environment to use ('global', 'usgov', 'china') (default "global")
  -c, --config string        config file (default is $HOME/.az-pim-cli.yaml)
      --debug                Enable debug logging
  -h, --help                 help for az-pim-cli
      --tenant-id string     Tenant ID of your own app registration, required for Entra role/group commands (see README)

Use "az-pim-cli [command] --help" for more information about a command.

```

### List eligible role assignments

#### Azure resources
> List [azure resources](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ActivationMenuBlade/~/azurerbac)

```bash
$ az-pim-cli list resources
```

<details>
<summary>Example</summary>

```bash
# List eligible Azure resource role assignments
$ az-pim-cli list resources
== S100-Example-Subscription ==
        - Contributor
        - Owner
== S1337-Another-Subscription ==
        - Contributor
```

</details>

#### Groups
> List [groups](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ActivationMenuBlade/~/aadgroup)
>
> Requires `--client-id`/`--tenant-id` (or config/env) - see [Prerequisites](#entra-roles-and-groups).

```bash
$ az-pim-cli list groups
```

<details>
<summary>Example</summary>

```bash
# List eligible group assignments
$ az-pim-cli list groups
== my-entra-id-group ==
         - Owner
```

</details>

#### Entra roles
> List [entra roles](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ActivationMenuBlade/~/aadmigratedroles)
>
> Requires `--client-id`/`--tenant-id` (or config/env) - see [Prerequisites](#entra-roles-and-groups).

```bash
$ az-pim-cli list roles
```

<details>
<summary>Example</summary>

```bash
# List eligible Entra role assignments
$ az-pim-cli list roles
== Global Reader ==
         - Global Reader
```

</details>

### List role activation requests

#### Azure resources
> List [pending azure resource requests](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ApproveRequestMenuBlade/~/azurerbac) awaiting your approval

```bash
$ az-pim-cli requests resources --help
Query Azure PIM for resource role activation requests awaiting your approval (azure resources)

Usage:
  az-pim-cli requests resource [flags]

Aliases:
  resource, r, res, resource, resources, sub, subs, subscriptions

Global Flags:
      --mine                 List your own requests instead of requests awaiting your approval
  -n, --name string          Filter by the name of the resource
  -p, --prefix string        Filter by the name prefix of the resource (e.g. 'S399'). Alternative to 'name'.
  -u, --requestor string     Filter by requestor display name or email (partial match)
  -r, --role string          Filter by role name (e.g. 'Owner')
      --status string        Which requests to list ('pending', 'all') (default "pending")
```

<details>
<summary>Example</summary>

```bash
# List pending requests awaiting your approval
$ az-pim-cli requests resources
ID                                    STATUS           REQUESTOR                        RESOURCE                   ROLE         START                 DURATION  REASON     TICKET      CREATED
8f1d3c52-6b0e-4a5f-9d8c-1e2a3b4c5d60  PendingApproval  Jane Doe <jane.doe@example.com>  S100-Example-Subscription  Contributor  2026-12-16T02:00:00Z  PT8H      Debugging  Jira INC-1  2026-12-16T02:00:00Z

# Filter by requestor and resource prefix
$ az-pim-cli requests resources --requestor jane --prefix s100

# List all of your own requests, regardless of status
$ az-pim-cli requests resources --mine --status all
```

</details>

### Approve or deny a role activation request

#### Azure resources
> Approve or deny an [azure resource request](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ApproveRequestMenuBlade/~/azurerbac) awaiting your approval

The `--id` is the one shown in the `ID` column of `az-pim-cli requests resource`. Azure PIM requires
a justification for a decision; when approving, `--reason` defaults to the reason the requestor gave
for the activation.

```bash
$ az-pim-cli approve resource --help
Approve a resource role activation request awaiting your approval (azure resources)

Usage:
  az-pim-cli approve resource [flags]

Aliases:
  resource, r, res, resource, resources, sub, subs, subscriptions

Global Flags:
      --dry-run              Display the request that would be approved, without approving it
      --id string            The id of the request to approve, as listed by 'az-pim-cli requests'
      --reason string        Reason for approving the request (defaults to the reason given by the requestor)
```

<details>
<summary>Example</summary>

```bash
# Approve a request
$ az-pim-cli approve resource --id 8f1d3c52-6b0e-4a5f-9d8c-1e2a3b4c5d60 --reason "Confirmed with the requestor"

# Show what would be approved, without approving it. Reuses the requestor's own reason
$ az-pim-cli approve resource --id 8f1d3c52-6b0e-4a5f-9d8c-1e2a3b4c5d60 --dry-run

# Deny a request. Unlike an approval, a denial always requires an explicit reason
$ az-pim-cli deny resource --id 8f1d3c52-6b0e-4a5f-9d8c-1e2a3b4c5d60 --reason "Please raise a change request first"
```

</details>

### Activate a role

#### Azure resources
> Activate [azure resources](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ActivationMenuBlade/~/azurerbac)

```bash
$ az-pim-cli activate resource
```

<details>
<summary>Examples</summary>

```bash
# Activate the first matching role for a resource with the prefix 'S100'
$ az-pim-cli activate resource --prefix S100
time=2024-11-20T08:08:08.534+01:00 level=INFO msg="Requesting activation" role=Contributor scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 reason="" ticketNumber="" ticketSystem="" duration=480 startDateTime=""
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="The role assignment request was successful" status=Provisioned
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="Request completed" role=Contributor scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 status=Provisioned

# Activate a specific role ('Owner') for a resource with the prefix 's100'
$ az-pim-cli activate resource --prefix s100 --role owner
time=2024-11-20T08:08:08.534+01:00 level=INFO msg="Requesting activation" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 reason="" ticketNumber="" ticketSystem="" duration=480 startDateTime=""
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="The role assignment request was successful" status=Provisioned
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="Request completed" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 status=Provisioned

# Activate a specific role ('Owner') for a resource with a narrower scope
$ az-pim-cli activate resource --name S100-Example-Subscription --scope /subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83/resourceGroups/example-rg --role Owner
time=2024-11-20T08:08:08.534+01:00 level=INFO msg="Requesting activation" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83/resourceGroups/example-rg reason="" ticketNumber="" ticketSystem="" duration=480 startDateTime=""
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="The role assignment request was successful" status=Provisioned
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="Request completed" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83/resourceGroups/example-rg status=Provisioned

# Activate a resource role and specify a ticket number for the activation
$ az-pim-cli activate resource --name S100-Example-Subscription --role Owner --ticket-system Jira --ticket-number T-1337
time=2024-11-20T08:08:08.534+01:00 level=INFO msg="Requesting activation" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 reason="" ticketNumber=T-1337 ticketSystem=Jira duration=480 startDateTime=""
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="The role assignment request was successful" status=Provisioned
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="Request completed" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 status=Provisioned

# Activate a resource role and specify the start time for the activation. Uses the local timezone.
$ az-pim-cli activate resource --name S100-Example-Subscription --role Owner --start-time 14:30
time=2024-11-20T08:08:08.534+01:00 level=INFO msg="Requesting activation" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 reason="" ticketNumber=T-1337 ticketSystem=Jira duration=480 startDateTime=2024-11-20T14:30:00+01:00
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="The role assignment request was successful" status=Provisioned
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="Request completed" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 status=Provisioned

# Activate a resource role and specify the start time and start date for the activation. Uses the local timezone.
$ az-pim-cli activate resource --name S100-Example-Subscription --role Owner --start-date 31/12/2024 --start-time 09:30
time=2024-11-20T08:08:08.534+01:00 level=INFO msg="Requesting activation" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 reason="" ticketNumber=T-1337 ticketSystem=Jira duration=480 startDateTime=2024-12-31T09:30:00+01:00
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="The role assignment request was successful" status=Provisioned
time=2024-11-20T08:08:20.129+01:00 level=INFO msg="Request completed" role=Owner scope=/subscriptions/6d80fbe7-7508-46e8-9fbf-a9d2e0dfec83 status=Provisioned
```

</details>

#### Groups
> Activate [groups](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ActivationMenuBlade/~/aadgroup)
>
> Requires `--client-id`/`--tenant-id` (or config/env) - see [Prerequisites](#entra-roles-and-groups).

```bash
$ az-pim-cli activate group
```

<details>
<summary>Example</summary>

> :information_source: See examples under [Activate - Azure resources](#azure-resources-1) for additional parameters.

```bash
# Activate the first matching role for the group 'my-entra-id-group'
$ az-pim-cli activate group --name my-entra-id-group --duration 5
time=2026-08-26T08:08:08.534+02:00 level=INFO msg="Requesting activation" role=Owner scope=my-entra-id-group reason=config ticketNumber="" ticketSystem="" duration=5 startDateTime=2026-08-26T08:08:08+02:00 cloud=global
time=2026-08-26T08:08:08.900+02:00 level=INFO msg="The role assignment request was successful" status=PendingProvisioning
time=2026-08-26T08:08:08.900+02:00 level=INFO msg="Request completed" role=Owner scope=my-entra-id-group status=PendingProvisioning
```

</details>

#### Entra roles
> Activate [entra roles](https://portal.azure.com/#view/Microsoft_Azure_PIMCommon/ActivationMenuBlade/~/aadmigratedroles)
>
> Requires `--client-id`/`--tenant-id` (or config/env) - see [Prerequisites](#entra-roles-and-groups).

```bash
$ az-pim-cli activate role
```
<details>
<summary>Example</summary>

> :information_source: See examples under [Activate - Azure resources](#azure-resources-1) for additional parameters.

```bash
# Activate the first matching role for the Entra role 'Global Reader'
$ az-pim-cli activate role --name "Global Reader" --duration 5
time=2026-08-26T08:08:08.534+02:00 level=INFO msg="Requesting activation" role="Global Reader" scope="Global Reader" reason=config ticketNumber="" ticketSystem="" duration=5 startDateTime=2026-08-26T08:08:08+02:00 cloud=global
time=2026-08-26T08:08:08.900+02:00 level=INFO msg="The role assignment request was successful" status=Granted
time=2026-08-26T08:08:08.900+02:00 level=INFO msg="Request completed" role="Global Reader" scope="Global Reader" status=Granted
```

> :information_source: `role` and `scope` are the same value for Entra roles.

</details>

### Configuration options

#### YAML file
You may define configuration options in a YAML file.
By default, the program will use the file ~/.az-pim-cli.yaml ($HOME/.az-pim-cli.yaml), if present. You may override this path with the command line flag `--config [PATH]`.

```bash
$ cat ~/.az-pim-cli.yaml
reason: static-reason
ticketSystem: System
ticketNumber: T-1337
duration: 5
cloud: global
clientId: 00000000-0000-0000-0000-000000000001
tenantId: 00000000-0000-0000-0000-000000000002
authMethod: browser
```

#### Environment variables
You may also define these configuration options as environment variables by prefixing any global variable with `PIM_`.

```bash
export PIM_DURATION=30
export PIM_CLOUD=global
export PIM_CLIENTID=00000000-0000-0000-0000-000000000001
export PIM_TENANTID=00000000-0000-0000-0000-000000000002
export PIM_AUTHMETHOD=browser
```

### Troubleshooting

To ease the process of troubleshooting, you can add the flag `--debug` to enable debug logging.

> :warning: Debug logs contain sensitive information. Take care to sensor any sensitive data before sharing the output.

```bash
$ az-pim-cli activate role --name my-entra-id-role --duration 5 --debug
```

## Testing

To run the unit tests, run the following command from the project root:

```bash
$ go test -v ./...
```

## Contributing

Want to contribute to the project? There are a few things you need to know.

See [CONTRIBUTING](./CONTRIBUTING.md) to get started

## Creating the `az-pim-cli` app registration in Azure

> You'll need permissions to create App Registrations in your Azure tenant to complete these steps.

1. Create a new App Registration in Azure by following the steps in [Create an App Registration by hand in the Azure Portal](#create-an-app-registration-by-hand-in-the-azure-portal) or [Create an App Registration with the Bicep template](#create-an-app-registration-with-the-bicep-template).
2. You might need to grant admin consent for these permissions (either yourself, if you're able to, or ask your tenant admin to).
3. Note the app's **Application (client) ID** and **Directory (tenant) ID** from the **Overview** page. Pass them to `az-pim-cli` via `--client-id`/`--tenant-id` (or the `clientId`/`tenantId` config, or `PIM_CLIENTID`/`PIM_TENANTID` env vars - see [Configuration options](#configuration-options)).

### Create an App Registration by hand in the Azure Portal

1. Create a new app registration in the [Entra admin center's App Registrations page](https://entra.microsoft.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade/quickStartType~/null/sourceType/Microsoft_AAD_IAM) or the [Azure Portal's App Registrations page](https://portal.azure.com/#view/Microsoft_AAD_RegisteredApps/ApplicationsListBlade)
2. Open the new app's **Authentication**:
    - Click **Add a platform**, choose **Mobile and desktop applications**, and add the custom redirect URI `http://localhost` (used by the default browser sign-in).
    - Find the **Settings** tab, and enable **Allow public client flows** (used by `--auth-method devicecode`). Make sure to save your changes.
3. Open **API permissions**, click **Add a permission** and select **Microsoft Graph**. Choose **Delegated permissions**, and add:
   - `RoleEligibilitySchedule.Read.Directory`
   - `RoleAssignmentSchedule.ReadWrite.Directory`
   - `PrivilegedEligibilitySchedule.Read.AzureADGroup`
   - `PrivilegedAssignmentSchedule.ReadWrite.AzureADGroup`

### Create an App Registration with the Bicep template

> The App Registration Bicep template uses the [Microsoft Graph Bicep Extension](https://learn.microsoft.com/en-us/community/content/microsoft-graph-bicep-extension). The dynamic version, referenced as `graphV1` in [`graph-app-registration.bicep`](./modules/graph-app-registration.bicep), is defined in [`bicepconfig.json`](./bicepconfig.json).
>
> Note that you might need to adjust the `targetScope` in the Bicep template `app-reg.bicep`, depending on your level of access in the tenant.

1. Make sure [`azure-cli`](https://learn.microsoft.com/en-us/cli/azure/?view=azure-cli-latest) is installed
2. Run the following:
    ```sh
    # Authenticate with azure-cli
    az login --allow-no-subscriptions

    # Create the app registration. See https://learn.microsoft.com/en-us/azure/reliability/regions-list?tabs=all#azure-regions-list-1 for a list of locations. Use the 'Programmatic name'.
    az deployment sub create --location <location> --template-file app-reg.bicep
    ```
