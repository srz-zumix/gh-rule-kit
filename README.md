# gh-rule-kit

gh extension of github rules api

## Installation

```sh
gh extension install srz-zumix/gh-rule-kit
```

## Shell Completion

**Workaround Available!** While gh CLI doesn't natively support extension
completion, we provide a patch script that enables it.

The `--rule` and `--enforcement` options support completion, including repeated
and comma-separated values.

**Prerequisites:** Before setting up gh-rule-kit completion, ensure gh CLI
completion is configured for your shell. See
[gh completion documentation](https://cli.github.com/manual/gh_completion) for
setup instructions.

For detailed installation instructions and setup for each shell, see the
[Shell Completion Guide](https://github.com/srz-zumix/go-gh-extension/blob/main/docs/shell-completion.md).

## Global Options

All commands support the following global options:

- `--read-only`: Run in read-only mode (prevent write operations). When enabled,
  commands that would modify resources (create, update, delete, import, migrate)
  will be blocked, allowing safe inspection and testing without making actual
  changes.
- `-L, --log-level <level>`: Set log level: {debug|info|warn|error} (default:
  "info")

## Commands

### Branch Protection Rules

#### Delete branch protection settings

```sh
gh rule-kit repo branch-protection delete <branch> [-R <repo>]
```

Remove the protection settings from a branch. If repo is not specified, the
current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### Get branch protection settings

```sh
gh rule-kit repo branch-protection get <branch> [-R <repo>]
```

Get the protection settings for a specific branch. If repo is not specified, the
current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### List protected branches

```sh
gh rule-kit repo branch-protection list [-R <repo>]
```

List all protected branches for a repository. If repo is not specified, the
current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

### Tag Protection Rules

#### Delete tag protection settings

```sh
gh rule-kit repo tag-protection delete <pattern> [-R <repo>]
```

Remove the protection settings from a tag pattern. If repo is not specified, the
current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### Get tag protection settings

```sh
gh rule-kit repo tag-protection get <pattern> [-R <repo>]
```

Get the protection settings for a specific tag pattern. If repo is not
specified, the current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### List tag protection settings

```sh
gh rule-kit repo tag-protection list [-R <repo>]
```

List all tag protection settings for a repository. If repo is not specified, the
current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

### Repository Rulesets

#### Delete a repository ruleset

```sh
gh rule-kit repo delete <ruleset-id> [-R <repo>]
```

Delete a specific repository ruleset by its ID. If repo is not specified, the
current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### Export a repository ruleset to JSON file

```sh
gh rule-kit repo export <ruleset-id> [-R <repo>] [-o <output>] [-p]
```

Export a specific repository ruleset by its ID to a JSON file. If repo is not
specified, the current repository will be used. The exported JSON can be used
for backup or to import into another repository.

**Options:**

- `-p, --includes-parent`: Include parent rulesets (default: false)
- `-o, --output <output>`: Output file path (optional, defaults to stdout)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### Get a repository ruleset

```sh
gh rule-kit repo get <ruleset-id> [-R <repo>] [-p]
```

Get detailed information about a specific repository ruleset by its ID. If repo
is not specified, the current repository will be used.

**Options:**

- `-p, --includes-parent`: Include parent rulesets (default: false)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### Import a repository ruleset from JSON file

```sh
gh rule-kit repo import <input> [-R <repo>] [-c] [--usermap <file>]
```

Import a repository ruleset from a JSON file. If repo is not specified, the
current repository will be used. Use --create-if-none flag to create a new
ruleset if it does not exist. When --usermap is specified, source user logins in
User-type bypass actors are automatically converted to destination logins using
the mapping file (as produced by 'user map' in gh-team-kit).

**Options:**

- `-c, --create-if-none`: Create a new ruleset if it does not exist (default:
  false)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)
- `--usermap <file>`: User mapping file for User-type bypass actors in the
  target repository ruleset (as produced by 'user map' in gh-team-kit)
  (optional)

#### List repository rulesets

```sh
gh rule-kit repo list [-R <repo>] [-p] [--branch <branch>] \
  [--enforcement <status>[,<status>...]] [--rule <type>[,<type>...]] \
  [--format json [-q <expression> | -t <template>]]
```

List rulesets for a repository. If repo is not specified, the current repository
will be used. Use `--branch` to select branch and push rulesets, `--enforcement`
to filter their statuses, and `--rule` to show selected rule settings.

**Options:**

- `--branch <branch>`: Select rulesets applicable to a valid branch name
  (optional; the branch need not exist; wildcard characters are not allowed)
- `--enforcement <status>[,<status>...]`: Select `active`, `evaluate`,
  `disabled`, or `all`; repeatable, with no empty or duplicate values, and `all`
  cannot be combined with another value (optional; requires `--branch`; default:
  `active`)
- `--format json`: Output JSON (optional; default: table)
- `-p, --includes-parent`: Include parent rulesets; with `--branch`, also
  include fork-root push rulesets (default: true with `--branch`, otherwise
  false; use `--includes-parent=false` to exclude them)
- `-q, --jq <expression>`: Filter JSON output (optional; requires
  `--format json`)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)
- `--rule <type>[,<type>...]`: Show the configured state and parameters for
  selected rule types; repeatable (optional, default: summary only)
- `-t, --template <template>`: Format JSON output using a Go template (optional;
  requires `--format json`)

Examples:

```sh
gh rule-kit repo list --branch main
gh rule-kit repo list --branch feature/example --enforcement active,evaluate \
  --rule pull_request
gh rule-kit repo list --branch main --enforcement all --includes-parent=false \
  --format json
```

With `--branch`, active branch rulesets are determined using GitHub's branch
rules API, with empty rulesets matched separately. Evaluate and disabled
rulesets are condition-matched candidates, not enforced rules. Push rulesets
apply to pushes regardless of branch. Legacy branch protection and individual
bypass permissions are not included. GitHub may hide rulesets from users without
sufficient access; inaccessible details, unsupported conditions, or unavailable
fork-root metadata cause an error rather than an incomplete result.

For example, `gh rule-kit repo list --rule pull_request,required_signatures`
shows those rules for each ruleset. Rule types use GitHub API names; an invalid
type prints the available names. Without `--branch`, rule details require one
additional API request per ruleset. With `--branch`, candidate details are
retrieved for matching and reused by `--rule`. A rule's configured state is
separate from the ruleset's enforcement status. Parameter fields are limited to
those supported by the GitHub client.

Supported rule types: `branch_name_pattern`, `code_coverage`, `code_scanning`,
`commit_author_email_pattern`, `commit_message_pattern`,
`committer_email_pattern`, `copilot_code_review`, `creation`, `deletion`,
`file_extension_restriction`, `file_path_restriction`, `max_file_path_length`,
`max_file_size`, `merge_queue`, `non_fast_forward`, `pull_request`,
`repository_create`, `repository_delete`, `repository_name`,
`repository_transfer`, `repository_visibility`, `required_deployments`,
`required_linear_history`, `required_signatures`, `required_status_checks`,
`tag_name_pattern`, `update`, and `workflows`.

#### Migrate repository rulesets to another repository

```sh
gh rule-kit repo migrate <dst-repo> [ruleset-id...] [-R <repo>] \
  [--github-actions-app-id <id>] [--usermap <file>]
```

Migrate repository rulesets from source repository to destination repository. If
ruleset IDs are not specified, all rulesets will be migrated. Source repository
is specified with --repo flag, destination repository is specified as the first
argument. When --usermap is specified, source user logins in User-type bypass
actors are mapped to destination logins using the mapping file (as produced by
'user map' in gh-team-kit).

**Options:**

- `--github-actions-app-id <id>`: The GitHub Actions App ID for integration
  mapping (optional, default: 0)
- `-R, --repo <repo>`: The source repository in the format 'owner/repo'
  (optional, defaults to current repository)
- `--usermap <file>`: User mapping file to map source User-type bypass actor
  logins to destination logins (as produced by 'user map' in gh-team-kit)
  (optional)

#### Convert a branch protection rule to a ruleset

```sh
gh rule-kit repo from-branch-protection <branch> [-R <repo>] [-n] [--delete]
```

Convert a branch protection rule to a repository ruleset and display the result.
Use `--dryrun` (`-n`) to preview the converted ruleset without creating it.

The following branch protection settings are converted:

| Branch Protection Setting | Ruleset Equivalent |
| --- | --- |
| Require linear history | `required_linear_history` rule |
| Allow force pushes (disabled) | `non_fast_forward` rule |
| Allow deletions (disabled) | `deletion` rule |
| Block creations | `creation` rule |
| Require signed commits | `required_signatures` rule |
| Required status checks | `required_status_checks` rule |
| Required pull request reviews | `pull_request` rule |
| Resolve conversations | `required_review_thread_resolution` (`pull_request`) |
| Do not include administrators | Repository Admin bypass actor |

**Note:** Push-access restrictions (`Restrictions`) cannot be directly converted
to rulesets and are reported as warnings.

**Options:**

- `--delete`: Delete the original branch protection rule after successful
  conversion (default: false)
- `-n, --dryrun`: Print the ruleset that would be created without actually
  creating it (default: false)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

#### Convert a tag protection rule to a ruleset

```sh
gh rule-kit repo from-tag-protection <pattern> [-R <repo>] [-n] [--delete]
```

Convert a tag protection rule to a repository ruleset and display the result.
Use `--dryrun` (`-n`) to preview the converted ruleset without creating it.

The converted ruleset targets `refs/tags/<pattern>` and applies:

- `creation` rule
- `update` rule
- `deletion` rule

**Options:**

- `--delete`: Delete the original tag protection rule after successful
  conversion (default: false)
- `-n, --dryrun`: Print the ruleset that would be created without actually
  creating it (default: false)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

### Repository Rule Suite Insights

#### List repository rule suites

```sh
gh rule-kit repo insight list [-R <repo>] [--ref <ref>] \
  [--time-period <period>] [--actor-name <name>] [--result <result>]
```

List all rule suites for a repository. If repo is not specified, the current
repository will be used. Rule suites represent evaluations of repository rules.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)
- `--ref <ref>`: Filter by ref name (e.g., 'main', 'refs/heads/main') (optional)
- `--time-period <period>`: Filter by time period (e.g., 'hour', 'day', 'week',
  'month') (optional)
- `--actor-name <name>`: Filter by actor name (optional)
- `--result <result>`: Filter by rule suite result (e.g., 'pass', 'fail',
  'bypass') (optional)

**Note:** This feature requires the Rule Suites API which is not yet fully
implemented in go-github v73. The command structure is prepared for future
implementation.

#### Get a repository rule suite

```sh
gh rule-kit repo insight get <rule-suite-id> [-R <repo>]
```

Get detailed information about a specific repository rule suite by its ID. If
repo is not specified, the current repository will be used.

**Options:**

- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)

**Note:** This feature requires the Rule Suites API which is not yet fully
implemented in go-github v73. The command structure is prepared for future
implementation.

### Repository Push Rule Bypass Requests

Only push rule bypass requests (delegated bypass of push rulesets) are
supported. Branch and tag rulesets have no bypass request API; bypasses of them
can be inspected with `insight list --result bypass`.

#### Get a repository push rule bypass request

```sh
gh rule-kit repo bypass get <bypass-request-number> [-R <repo>]
```

Get detailed information about a request to bypass push rules, including the
violated rulesets and reviewer responses, by its number. If repo is not
specified, the current repository will be used.

**Options:**

- `--format <format>`: Output format: {json} (optional)
- `-q, --jq <expression>`: Filter JSON output using a jq expression (optional)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)
- `-t, --template <string>`: Format JSON output using a Go template (optional)

#### List repository push rule bypass requests

```sh
gh rule-kit repo bypass list [-R <repo>] [--reviewer <user>] \
  [--requester <user>] [--time-period <period>] [--status <status>]
```

List requests made by users to bypass push rules for a repository. If repo is
not specified, the current repository will be used. When `--time-period` is
omitted, the API returns requests from the past day.

**Options:**

- `--format <format>`: Output format: {json} (optional)
- `-q, --jq <expression>`: Filter JSON output using a jq expression (optional)
- `-R, --repo <repo>`: The repository in the format 'owner/repo' (optional,
  defaults to current repository)
- `--requester <user>`: Filter by the handle of the user who requested the
  bypass (optional)
- `--reviewer <user>`: Filter by the handle of the user who reviewed the bypass
  request (optional)
- `--status <status>`: Filter by request status: {completed|cancelled|approved|
  expired|deleted|denied|open|all} (optional, API default: all)
- `--time-period <period>`: Filter by time period: {hour|day|week|month}
  (optional, API default: day)
- `-t, --template <string>`: Format JSON output using a Go template (optional)

### Organization Rulesets

#### List organization rulesets

```sh
gh rule-kit org list [--owner <owner>] [--rule <type>[,<type>...]] \
  [--format json [-q <expression> | -t <template>]]
```

List all rulesets for an organization. If org is not specified, the current
repository's organization will be used. Use `--rule` to show selected rule
settings for each ruleset.

**Options:**

- `--format json`: Output JSON (optional; default: table)
- `-q, --jq <expression>`: Filter JSON output (optional; requires
  `--format json`)
- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)
- `--rule <type>[,<type>...]`: Show the configured state and parameters for
  selected rule types; repeatable (optional, default: summary only)
- `-t, --template <template>`: Format JSON output using a Go template (optional;
  requires `--format json`)

For example, `gh rule-kit org list --rule pull_request,required_signatures`
shows those rules for each ruleset. See
[repository list](#list-repository-rulesets) for supported rule types. Rule
details require one additional API request per ruleset. A rule's configured
state is separate from the ruleset's enforcement status. Parameter fields are
limited to those supported by the GitHub client.

#### Get an organization ruleset

```sh
gh rule-kit org get <ruleset-id> [--owner <owner>]
```

Get detailed information about a specific organization ruleset by its ID. If org
is not specified, the current repository's organization will be used.

**Options:**

- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)

#### Export an organization ruleset to JSON file

```sh
gh rule-kit org export <ruleset-id> [--owner <owner>] [-o <output>]
```

Export a specific organization ruleset by its ID to a JSON file. If org is not
specified, the current repository's organization will be used. The exported JSON
can be used for backup or to import into another organization.

**Options:**

- `-o, --output <output>`: Output file path (optional, defaults to stdout)
- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)

#### Import an organization ruleset from JSON file

```sh
gh rule-kit org import <input> [--owner <owner>] [-c] [--usermap <file>]
```

Import an organization ruleset from a JSON file. If org is not specified, the
current repository's organization will be used. Use --create-if-none flag to
create a new ruleset if it does not exist. When --usermap is specified, source
user logins in User-type bypass actors are automatically converted to
destination logins using the mapping file (as produced by 'user map' in
gh-team-kit).

**Options:**

- `-c, --create-if-none`: Create a new ruleset if it does not exist (default:
  false)
- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)
- `--usermap <file>`: User mapping file for User-type bypass actors in the
  target organization ruleset (as produced by 'user map' in gh-team-kit)
  (optional)

#### Migrate organization rulesets to another organization

```sh
gh rule-kit org migrate <[HOST/]src-org> <[HOST/]dst-org> [ruleset-id...] \
  [--github-actions-app-id <id>] [--usermap <file>]
```

Migrate organization rulesets from source organization to destination
organization. If ruleset IDs are not specified, all rulesets will be migrated.
Source organization is specified as the first argument, destination organization
is specified as the second argument. When --usermap is specified, source user
logins in User-type bypass actors are mapped to destination logins using the
mapping file (as produced by 'user map' in gh-team-kit).

**Options:**

- `--github-actions-app-id <id>`: The GitHub Actions App ID for integration
  mapping (optional, default: 0)
- `--usermap <file>`: User mapping file to map source User-type bypass actor
  logins to destination logins (as produced by 'user map' in gh-team-kit)
  (optional)

#### Delete an organization ruleset

```sh
gh rule-kit org delete <ruleset-id> [--owner <owner>]
```

Delete a specific organization ruleset by its ID. If org is not specified, the
current repository's organization will be used.

**Options:**

- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)

### Organization Rule Suite Insights

#### List organization rule suites

```sh
gh rule-kit org insight list [--owner <owner>] [--ref <ref>] \
  [--time-period <period>] [--actor-name <name>] [--result <result>]
```

List all rule suites for an organization. If org is not specified, the current
repository's organization will be used. Rule suites represent evaluations of
organization rules.

**Options:**

- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)
- `--ref <ref>`: Filter by ref name (e.g., 'main', 'refs/heads/main') (optional)
- `--time-period <period>`: Filter by time period (e.g., 'hour', 'day', 'week',
  'month') (optional)
- `--actor-name <name>`: Filter by actor name (optional)
- `--result <result>`: Filter by rule suite result (e.g., 'pass', 'fail',
  'bypass') (optional)

**Note:** This feature requires the Rule Suites API which is not yet fully
implemented in go-github v73. The command structure is prepared for future
implementation.

#### Get an organization rule suite

```sh
gh rule-kit org insight get <rule-suite-id> [--owner <owner>]
```

Get detailed information about a specific organization rule suite by its ID. If
org is not specified, the current repository's organization will be used.

**Options:**

- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)

**Note:** This feature requires the Rule Suites API which is not yet fully
implemented in go-github v73. The command structure is prepared for future
implementation.

### Organization Push Rule Bypass Requests

#### List organization push rule bypass requests

```sh
gh rule-kit org bypass list [--owner <owner>] [--repository-name <name>] \
  [--reviewer <user>] [--requester <user>] [--time-period <period>] \
  [--status <status>]
```

List requests made by users to bypass push rules within an organization. If
org is not specified, the current repository's organization will be used. When
`--time-period` is omitted, the API returns requests from the past day.

**Options:**

- `--format <format>`: Output format: {json} (optional)
- `-q, --jq <expression>`: Filter JSON output using a jq expression (optional)
- `--owner <owner>`: The organization name (optional, defaults to current
  repository's organization)
- `--repository-name <name>`: Filter by repository name (optional)
- `--requester <user>`: Filter by the handle of the user who requested the
  bypass (optional)
- `--reviewer <user>`: Filter by the handle of the user who reviewed the bypass
  request (optional)
- `--status <status>`: Filter by request status: {completed|cancelled|approved|
  expired|deleted|denied|open|all} (optional, API default: all)
- `--time-period <period>`: Filter by time period: {hour|day|week|month}
  (optional, API default: day)
- `-t, --template <string>`: Format JSON output using a Go template (optional)

### Enterprise Push Rule Bypass Requests

#### List enterprise push rule bypass requests

```sh
gh rule-kit enterprise bypass list --enterprise <[HOST/]enterprise> \
  [--organization-name <name>] [--reviewer <user>] [--requester <user>] \
  [--time-period <period>] [--status <status>]
```

List requests made by users to bypass push rules within an enterprise. When
`--time-period` is omitted, the API returns requests from the past day.

**Options:**

- `--enterprise <[HOST/]enterprise>`: The enterprise slug, optionally prefixed
  with the host (required)
- `--format <format>`: Output format: {json} (optional)
- `-q, --jq <expression>`: Filter JSON output using a jq expression (optional)
- `--organization-name <name>`: Filter by organization name (optional)
- `--requester <user>`: Filter by the handle of the user who requested the
  bypass (optional)
- `--reviewer <user>`: Filter by the handle of the user who reviewed the bypass
  request (optional)
- `--status <status>`: Filter by request status: {completed|cancelled|approved|
  expired|deleted|denied|open|all} (optional, API default: all)
- `--time-period <period>`: Filter by time period: {hour|day|week|month}
  (optional, API default: day)
- `-t, --template <string>`: Format JSON output using a Go template (optional)
