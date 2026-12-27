# pre-github

Self-hostable GitHub-compatible proxy to preview pull requests and issues before publishing.

Send a PR or an issue to your own pre-github instance with the same request you would send to GitHub. It stores the preview and renders it as a GitHub-looking page, highlights strings that look like personal information or secrets, and lets you delete the preview completely. When it looks right, send it to the real GitHub.

- **GitHub-compatible API (subset)**: `gh api --hostname <your-instance> repos/<owner>/<repo>/pulls ...` and `curl` work unchanged. PRs carry their diff as an extra `diff` field because there is no git server.
- **Preview pages**: Markdown body, per-file diff, comments, rendered like GitHub.
- **Leak highlight**: phone numbers, email addresses, home directory paths, and API-key-looking strings are marked on the page.
- **Delete**: one request or one button removes the preview from the database.

> pre-github is being rebuilt in Go as a proxy in front of GitHub: sync, CI, and a merge queue on top of the previews described here. This README describes the TypeScript implementation, which is the one to use today. The plan is in [documents/DIRECTION.md](documents/DIRECTION.md) (Japanese).

## Self-hosting

Requires Node.js 22.12 or later and a Cloudflare account (the free plan is enough).

```sh
git clone https://github.com/bannzai/pre-github.git
cd pre-github
npm ci
npx wrangler login
npx wrangler d1 create pre-github          # put the printed database_id into wrangler.jsonc
npx wrangler d1 migrations apply pre-github --remote
npx wrangler secret put PRE_GITHUB_TOKEN   # the only credential; choose a long random string
npx wrangler deploy
```

The deploy prints the URL of your instance (`https://pre-github.<account>.workers.dev`). Open it, enter the token once, and the pages are available in that browser.

## Usage

The scripts need `gh` and `jq`. Point them at your instance, and pass the `PRE_GITHUB_TOKEN` of your instance as `GH_ENTERPRISE_TOKEN` on each command rather than exporting it, because `gh` sends `GH_ENTERPRISE_TOKEN` to every GitHub Enterprise Server host, including one you may use in the same shell:
<!-- source: `gh help environment`: "GH_ENTERPRISE_TOKEN ... will be used when a command targets a GitHub Enterprise Server host"; https://github.com/cli/go-gh/blob/trunk/pkg/auth/auth.go : IsEnterprise is true for every host other than github.com, github.localhost, and *.ghe.com, which is how a pre-github instance is treated -->

```sh
export PRE_GITHUB_HOST=pre-github.<account>.workers.dev
```

Run the scripts in the directory of your own project, the one whose branch or issue you want to preview, and call them by the path of your pre-github checkout (`<path-to-pre-github>` below, such as the clone from Self-hosting). They read the branch, the diff, and the `origin` remote from the current directory.

Create a preview of a pull request from the current branch (`git diff <base>...HEAD` is sent as the diff):

```sh
cd <your-project>
GH_ENTERPRISE_TOKEN=<token> <path-to-pre-github>/scripts/preview-pr.sh --title "Add leak highlight" \
  --body-file body.md [--base origin/main] [--owner <owner>] [--repo <repo>]
```

Create a preview of an issue:

```sh
cd <your-project>
GH_ENTERPRISE_TOKEN=<token> <path-to-pre-github>/scripts/preview-issue.sh --title "Example" \
  --body-file body.md [--owner <owner>] [--repo <repo>]
```

`--owner` and `--repo` default to the `origin` remote. Each script prints the `html_url` of the preview, and exits 1 with the reason on stderr when the token is missing, the branch has no changes, or the API returns an error. `--help` lists the options.

Open the URL, fix `body.md` and send again until the page looks right, then send the same title and body to the real GitHub:

```sh
gh pr create --title "Add leak highlight" --body-file body.md [--base <branch>] [--repo <owner>/<repo>]
gh issue create --title "Example" --body-file body.md [--repo <owner>/<repo>]
```

When the preview used `--base`, `--owner`, or `--repo`, pass the same branch to `--base` (a branch name such as `main`, not `origin/main`) and the same `<owner>/<repo>` to `--repo`, so the real GitHub gets the diff and repository you reviewed. The scripts refuse a `PRE_GITHUB_HOST` of `github.com`, `ghe.com`, or a subdomain of either, which `gh` would send to the real GitHub.
<!-- source: https://github.com/cli/go-gh/blob/trunk/pkg/auth/auth.go : NormalizeHostname returns github.com for any host ending in .github.com, and IsTenancy treats hosts ending in .ghe.com as GitHub-hosted tenants, not enterprise hosts -->

Or call the API directly:

```sh
GH_ENTERPRISE_TOKEN=<token> gh api --hostname pre-github.<account>.workers.dev \
  repos/bannzai/pre-github/issues -f title='Example' -F body=@body.md
```

The response contains `html_url`. Open it to see the preview.

## Data handling

Your instance stores only what you send it (titles, bodies, diffs, comments) in your own D1 database, plus an `events` table with event kinds and timestamps for your own usage statistics. It makes no outbound requests, has no telemetry, and does not log request bodies. Deleting a preview removes it from the database.

## Development

How changes are verified is in [AGENTS.md](AGENTS.md). Requirements and constraints are in [documents/PROJECT.md](documents/PROJECT.md).

## Contact

bannzai.app@gmail.com

## License

[MIT](LICENSE)
