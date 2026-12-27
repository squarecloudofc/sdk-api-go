<p align="center">
  <a href="https://docs.squarecloud.app/en/sdks/introduction"><img alt="Square Cloud SDK for Go" src="https://cdn.squarecloud.app/png/github/cover/sdk-go.png" width="100%"></a>
</p>

<h1 align="center">Square Cloud SDK for Go</h1>

<p align="center"><code>github.com/squarecloudofc/sdk-api-go/v4</code> is the official Go client for <a href="https://squarecloud.app/en">Square Cloud</a>, the all-in-one cloud hosting platform. Deploy, control and monitor Discord bots, websites, APIs and databases from your own code.</p>

<div align="center">
  <a href="https://pkg.go.dev/github.com/squarecloudofc/sdk-api-go/v4"><img alt="Go Reference" src="https://pkg.go.dev/badge/github.com/squarecloudofc/sdk-api-go/v4.svg"></a>
  <img alt="License" src="https://img.shields.io/github/license/squarecloudofc/sdk-api-go">
</div>

- **Zero runtime dependencies.**
- Runs on **Go 1.22** or newer. Every method takes a `context.Context`, and a `*Client` is safe for concurrent use.
- Covers all **74 operations** of the Square Cloud API, checked against the pinned OpenAPI spec on every CI run.
- Uploads and snapshot downloads **stream** without loading files into memory, and realtime logs and usage arrive through an **iterator** (`Next`).
- **One error type**, `*APIError`, for every API, network and local failure.

<table>
<tr>
<td width="33%" valign="top"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/tile/cloud-dark.png"><img alt="A cloud that takes an upload" src="https://cdn.squarecloud.app/png/github/tile/cloud-light.png" width="100%"></picture><br><b>Deploy</b><br>Create an application from a zip and commit new files.</td>
<td width="33%" valign="top"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/tile/controls-dark.png"><img alt="Three applications with start, stop and restart buttons" src="https://cdn.squarecloud.app/png/github/tile/controls-light.png" width="100%"></picture><br><b>Control</b><br>Start, stop, restart and read the status.</td>
<td width="33%" valign="top"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/tile/streams-dark.png"><img alt="Lines of a live log" src="https://cdn.squarecloud.app/png/github/tile/streams-light.png" width="100%"></picture><br><b>Follow in real time</b><br>Logs and usage as they happen.</td>
</tr>
<tr>
<td width="33%" valign="top"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/tile/databases-dark.png"><img alt="A database cylinder" src="https://cdn.squarecloud.app/png/github/tile/databases-light.png" width="100%"></picture><br><b>Databases</b><br>PostgreSQL, MySQL, MongoDB and Redis.</td>
<td width="33%" valign="top"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/tile/snapshots-dark.png"><img alt="Snapshots on a timeline" src="https://cdn.squarecloud.app/png/github/tile/snapshots-light.png" width="100%"></picture><br><b>Snapshots</b><br>Create, download and restore.</td>
<td width="33%" valign="top"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/tile/domains-dark.png"><img alt="An address bar with a padlock" src="https://cdn.squarecloud.app/png/github/tile/domains-light.png" width="100%"></picture><br><b>Domains and network</b><br>Custom domains, analytics and cache.</td>
</tr>
</table>

[Documentation](https://docs.squarecloud.app/en/sdks/go/client) · [Releases](https://github.com/squarecloudofc/sdk-api-go/releases) · [Migration guide](MIGRATION.md)

Other official SDKs: [JavaScript and TypeScript](https://github.com/squarecloudofc/sdk-api-js) · [Python](https://github.com/squarecloudofc/sdk-api-py) · [Blob Storage for JavaScript](https://github.com/squarecloudofc/sdk-blob-js). No code to write? Use the [CLI](https://github.com/squarecloudofc/cli), the [GitHub Action](https://github.com/squarecloudofc/github-action) or the [VS Code extension](https://github.com/squarecloudofc/vscode-extension).

**On this page:** [Installation](#installation) · [API key](#api-key) · [Quick start](#quick-start) · [Configuration](#configuration) · [API](#api) · [Usage](#usage) · [Errors](#errors) · [Retries, timeouts and rate limits](#retries-timeouts-and-rate-limits) · [Development](#development)

## Installation

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/install-dark.png"><img alt="One command installs the SDK" src="https://cdn.squarecloud.app/png/github/band/install-light.png" width="100%"></picture></p>

```bash
go get github.com/squarecloudofc/sdk-api-go/v4
```

The SDK needs Go 1.22 or newer.

## API key

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/key-dark.png"><img alt="An API key, its scopes and what it can reach" src="https://cdn.squarecloud.app/png/github/band/key-light.png" width="100%"></picture></p>

Create an API key at [squarecloud.app/account/security](https://squarecloud.app/account/security). You can limit a key to some scopes, such as `apps:read` or `apps:deploy`, and to some applications or databases. A call outside those limits returns an `*APIError` with 403 `MISSING_SCOPE` or `RESOURCE_NOT_ALLOWED`, and listings return only the resources that the key can see.

## Quick start

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/quick-dark.png"><img alt="Your code calls the API and the application is online" src="https://cdn.squarecloud.app/png/github/band/quick-light.png" width="100%"></picture></p>

```go
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/squarecloudofc/sdk-api-go/v4"
)

func main() {
	ctx := context.Background()
	c := squarecloud.New(os.Getenv("SQUARECLOUD_API_KEY"))

	me, err := c.Account.Me(ctx)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Hi %s, you have %d apps\n", me.User.Name, len(me.Applications))
	if len(me.Applications) == 0 {
		return
	}

	appID := me.Applications[0].ID
	if err := c.Apps.Restart(ctx, appID); err != nil {
		log.Fatal(err)
	}
	logs, err := c.Apps.Logs(ctx, appID)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(logs)
}
```

Every method takes `ctx` first, then the ids. Create one `*Client` and share it, because it is safe for concurrent use. [`example_test.go`](example_test.go) has more examples.

## Configuration

```go
c := squarecloud.New(key,
	squarecloud.WithBaseURL(url),            // default squarecloud.DefaultBaseURL
	squarecloud.WithTimeout(30*time.Second), // default 30 seconds
	squarecloud.WithMaxRetries(2),           // default 2
	squarecloud.WithHTTPClient(hc),          // default &http.Client{}
	squarecloud.WithUserAgent("my-tool/1"),  // default "squarecloud-sdk-go/<Version>"
)
```

| Option | Default | Notes |
|---|---|---|
| `apiKey`, the first argument of `New` | required | `New` cannot return an error. With an empty or whitespace-only key, every call except `Service.Status` fails with `INVALID_API_KEY` without sending anything. |
| `WithBaseURL(u)` | `DefaultBaseURL` | Sends the requests to a proxy or a test server instead of the Square Cloud API. A trailing `/` is removed. |
| `WithTimeout(d)` | 30 seconds | Applies only when `ctx` has no deadline. A value of 0 or less turns every time limit off, including the 2-minute minimum of long calls. See [Retries, timeouts and rate limits](#retries-timeouts-and-rate-limits). |
| `WithMaxRetries(n)` | 2 | A negative `n` counts as 0. |
| `WithHTTPClient(hc)` | `&http.Client{}` | `nil` keeps the default. Do not set `hc.Timeout`, because it would cut realtime streams and large downloads. |
| `WithUserAgent(ua)` | `squarecloud-sdk-go/<Version>` | Replaces the whole `User-Agent` header. |

The SDK never logs. To trace requests, wrap the `http.RoundTripper` of the client you pass to `WithHTTPClient`.

## API

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/api-dark.png"><img alt="Typed calls to every part of the platform" src="https://cdn.squarecloud.app/png/github/band/api-light.png" width="100%"></picture></p>

Wherever a method takes an application id, you can pass the composite id `"<appId>-<workspaceId>"` instead. It acts on an application that another account shares with you through a workspace. Databases work the same way, with `"<databaseId>-<workspaceId>"`. Sharing calls (`Workspaces.Apps` and `Workspaces.Databases`) always take the plain id. A workspace can require two-factor authentication, and then returns 403 `TWO_FACTOR_REQUIRED` to a member without it.

| Group | Methods |
|---|---|
| `c.Account` | `Me`, `Snapshots(scope)` |
| `c.Service` | `Status` (works without an API key) |
| `c.AI` | `Chat` (OpenAI format, with up to 3 images; this SDK does not stream replies), `Decide(DecisionRequest)` → typed answers to up to 16 questions |
| `c.Apps` | `Create(zip)`, `Get`, `Delete`, `StatusAll(workspaceID)`, `Status`, `StatusRaw`, `Start`, `Stop`, `Restart`, `Logs`, `Metrics(id, rng)`, `Realtime`, `Domains`, `LoadBalancers`, `Commit(id, r, path, filename)` |
| `c.Apps.Deploys` | `SetWebhook(id, accessToken)`, `LinkGithubApp(id, repository, branch)`, `UnlinkGithubApp`, `List`, `Current` |
| `c.Apps.Envs` | `Get`, `Set(id, envs)` (merge), `Replace(id, envs)`, `Delete(id, keys...)` |
| `c.Apps.Files` | `List(id, path)`, `Read(id, path)` → `[]byte`, `Write(id, path, content)`, `Move(id, path, to)`, `Delete(id, path)` |
| `c.Apps.Snapshots` | `List`, `Create`, `Restore(id, name, versionID)`, `RestoreState` |
| `c.Apps.Network` | `Analytics(id, start, end, filters)`, `Errors(id, start, end, include4xx)`, `Logs(id, start, end)`, `Performance(id, start, end)`, `DNS`, `SetDomain(id, domain)`, `PurgeCache`, `Outbound` |
| `c.Databases` | `Create(DatabaseCreate)`, `Get`, `Update(id, DatabaseUpdate)`, `Delete`, `Start`, `Stop`, `Status`, `StatusRaw`, `Metrics(id, rng)`, `StatusAll`, `StatusAllIn(workspaceID)`, `Certificate`, `ResetCredentials(id, ResetPassword \| ResetCertificate)` → the new password, or `""` |
| `c.Databases.Snapshots` | `List`, `Create`, `Restore(id, name, versionID)`, `RestoreState` |
| `c.Workspaces` | `Create(name)`, `List`, `Get`, `Update(workspaceID, WorkspaceUpdate)`, `Delete`, `Leave` |
| `c.Workspaces.Members` | `Add(workspaceID, code, group)`, `AddUntil(workspaceID, code, group, expiresAt)`, `Update(workspaceID, memberID, group)`, `UpdateWith(workspaceID, memberID, WorkspaceMemberUpdate)`, `Remove(workspaceID, memberID)`, `InviteCode` |
| `c.Workspaces.Apps` | `Add(workspaceID, appID)`, `AddMany(workspaceID, appIDs...)`, `Remove(workspaceID, appID)` |
| `c.Workspaces.Databases` | `Add(workspaceID, databaseIDs...)`, `Remove(workspaceID, databaseID)` |
| `c` | `DownloadSnapshot(ctx, url, w)` |

- Types are structs whose fields follow the API's names, such as `CreatedAt` for `created_at`, so the [API reference](https://docs.squarecloud.app/en/api-reference/introduction) applies as it is. Fields that the API can send as `null` are pointers.
- `start` and `end` are `time.Time` values, and the SDK sends them in UTC.
- An id that is empty, `.` or `..` fails with `INVALID_ID` before anything is sent, because it would reach a different operation.
- `Network.Analytics`, `Errors` and `Performance` return `nil` when nothing was served in the period. An analytics provider is written as `"NAME (ASN)"`, such as `"GOOGLE (15169)"`, and the `Provider` filter takes that exact value. A filter that the API does not accept returns 400 `INVALID_FILTER`.
- `Metrics` returns the newest point first. `rng` is `"24h"`, the default that `""` also gets, or `"7d"`. With `"7d"`, the Pro and Enterprise plans get hourly points with the hour's average and peaks (`CPUMax`, `RAMMax`) for applications of 512 MB or more. Other plans and smaller applications get the 24-hour answer without an error, so check the points instead of assuming 7 days. Any other `rng` returns 400 `INVALID_PARAMETERS`. The 24-hour answer has a point every 5 minutes, or every 10 minutes for applications below 512 MB.
- `Service.Status` also lists the open `Incidents` and the `Components` that are not fully working. Its `Status` `"unknown"` means that the check could not run, not that the platform is down.
- `Network.Outbound` works for every application and lists the hosts it connected to in the last 15 minutes. It allows 10 calls a minute and returns 409 `OUTBOUND_UNAVAILABLE` where outbound connections are not recorded.
- The first time your account uses a domain, `Network.SetDomain` returns 403 `DOMAIN_NOT_VERIFIED`. Create the TXT record that `Message` gives, then call it again. A wildcard domain returns 400 `INVALID_DOMAIN`. A custom domain is fully set up when every `DNSRecord` that is neither `Fallback` nor `Optional` is `"active"`. `Optional` marks the SSL records of a domain behind your own proxy (`Proxied`), and `Observed` says what public DNS holds for a pending TXT record.
- A workspace member with the View or Manager role gets a `Database` with `Port` 0, because the API leaves the port out. Changing a database's `RAM` restarts PostgreSQL, MySQL and Redis, and the most is 32768 MB.
- `Members.AddUntil` and `Members.UpdateWith` set the date when a member's access ends, at most 365 days ahead. `UpdateWith` also clears it and turns the member's alerts on or off. An API key that adds a member or changes a role must hold the scopes of that role, or the call returns 403 `SCOPE_NOT_GRANTABLE`.
- `Envs` values can span several lines. `Envs.Set` and `Envs.Delete` return 409 `ENV_FILE_UNPARSEABLE` when the `.env` file cannot be read, and `Envs.Replace` rewrites it.

## Usage

### Uploads

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/uploads-dark.png"><img alt="A zip goes up and the application is online" src="https://cdn.squarecloud.app/png/github/band/uploads-light.png" width="100%"></picture></p>

`Apps.Create` and `Apps.Commit` take an `io.Reader` and stream it, so the file is never loaded into memory. A commit unpacks a `.zip` into `path`, where `""` is the application's root directory, and writes any other file to `path/<filename>`. The file name is the `filename` argument, or else the name of the `*os.File`, or else `app.zip` for a create and `commit.zip` for a commit. A zip over 100 MB fails with `FILE_TOO_LARGE`. When its size is known, as for an `*os.File`, nothing is sent. Otherwise the upload stops as soon as it passes 100 MB. An upload cut off before its end returns 400 `UPLOAD_ABORTED`, and a commit during maintenance returns 503 `CLUSTER_MAINTENANCE_TRY_LATER`, so try again in a few minutes.

```go
f, err := os.Open("app.zip")
if err != nil {
	log.Fatal(err)
}
defer f.Close()
app, err := c.Apps.Create(ctx, f)
if err != nil {
	log.Fatal(err)
}

patch, err := os.Open("main.py")
if err != nil {
	log.Fatal(err)
}
defer patch.Close()
err = c.Apps.Commit(ctx, app.ID, patch, "src", "") // The file lands at src/main.py.
```

### Files

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/files-dark.png"><img alt="Read, change and save the files of an application" src="https://cdn.squarecloud.app/png/github/band/files-light.png" width="100%"></picture></p>

```go
data, err := c.Apps.Files.Read(ctx, appID, "/package.json")
err = c.Apps.Files.Write(ctx, appID, "/logo.png", pngBytes)
err = c.Apps.Files.Move(ctx, appID, "/logo.png", "/assets/logo.png")
```

`Read` and `Write` keep text and binary files intact, byte for byte, and empty content creates an empty file. `Write` fails with `FILE_TOO_LARGE` before sending content over 10 MB, so upload larger files with `Apps.Commit`. The API returns 400 `WRITE_FAILED` when it cannot write the file. `Read` returns 413 `FILE_TOO_LARGE` for a file over 10 MB, and 400 `READ_FAILED` for a file the server cannot read. Your account can have at most 4 reads in progress at once, and a fifth returns 429 `RATE_LIMITED`, the same code as the account rate limit. `Write` returns 400 `SUBDOMAIN_REQUIRED` for a website configuration file without `SUBDOMAIN`. A workspace Maintainer, or a lower role, does not see restricted files such as `.env`, and gets 403 `PERMISSION_DENIED` when moving or deleting a directory that holds one. `List` returns 404 `FILE_NOT_FOUND` for a missing directory and 403 `BLOCKED_PATH` for a protected one. `Move` never replaces anything: it returns 409 `DESTINATION_EXISTS` when the new path already exists. Paths are at most 256 characters long.

### Snapshots

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/update-dark.png"><img alt="A snapshot, the new version and the application online again" src="https://cdn.squarecloud.app/png/github/band/update-light.png" width="100%"></picture></p>

`Create` returns `Pending: true` while the snapshot is still being taken, which is not an error. The snapshot then appears in `List` on its own, usually within 2 minutes. Poll `List` and do not call `Create` again, because `Create` allows one call every 3 minutes and each call counts against your plan's daily snapshot quota.

```go
snap, err := c.Apps.Snapshots.Create(ctx, appID)
if err != nil {
	log.Fatal(err)
}
if !snap.Pending {
	out, err := os.Create("snapshot.zip")
	if err != nil {
		log.Fatal(err)
	}
	defer out.Close()
	err = c.DownloadSnapshot(ctx, snap.URL, out) // Streamed to the file, never held in memory.
	if err != nil {
		log.Fatal(err)
	}
}

list, err := c.Apps.Snapshots.List(ctx, appID)
res, err := c.Apps.Snapshots.Restore(ctx, appID, list[0].Name, list[0].VersionID)
st := squarecloud.SnapshotRestoreState{State: "success"}
for res.Pending { // Still running. Follow it, and never call Restore again.
	time.Sleep(10 * time.Second)
	if st, err = c.Apps.Snapshots.RestoreState(ctx, appID); err != nil {
		log.Fatal(err)
	}
	res.Pending = st.State == "queued" || st.State == "running"
}
switch st.State {
case "success":
	fmt.Println("restored")
case "error":
	log.Fatal("restore failed: ", st.Code)
default: // "none" means that the result is no longer available.
	fmt.Println("restore result unknown")
}
```

Every listed `Snapshot` has a `VersionID`, which `Restore` takes, and a `URL`, a download link for `DownloadSnapshot` that is valid for 1 hour from when it was issued. Listings are cached, so a listed link can have only about 15 minutes left. Only `Create` can return an empty `URL` and `Key`, when the API key lacks the `snapshots:read` scope. Listings return 503 `SNAPSHOTS_UNAVAILABLE` while snapshot storage cannot answer, so try again in about 30 seconds. `DownloadSnapshot` never sends your API key with the download and never puts the link in its errors.

A restore that takes longer than about 90 seconds keeps running after the call returns. `Restore` then returns `Pending: true`, which is not an error. `RestoreState` reports the last restore. Its state is `queued` or `running` while the restore runs, with the current `Step`, and then `success` or `error`, with a `Code`, for 1 hour after it ends. It is `none` when there was no recent restore. `RestoreState` allows 30 calls a minute, so poll it every few seconds.

A restore can fail with these errors:

- 400 `MISSING_PARAMETERS`, `INVALID_SNAPSHOT_ID` or `INVALID_VERSION_ID`, and `SNAPSHOT_DATABASE_MISMATCH` for databases.
- 404 `APP_NOT_FOUND` or `DATABASE_NOT_FOUND`, `SNAPSHOT_NOT_FOUND`, `SNAPSHOT_RESTORE_FAILED`, `SNAPSHOT_CORRUPT`, `RESTORE_INTERRUPTED` or `CONTAINER_NOT_FOUND`.
- 409 `RESTORE_IN_PROGRESS` or `SNAPSHOT_IN_PROGRESS`, while another restore or a snapshot is running, `CONTAINER_TEMPORARILY_SUSPENDED` for a suspended application, and `UPGRADE_IN_PROGRESS` while a database engine is upgraded.
- 413 `PAYLOAD_TOO_LARGE`.
- 429 `DAILY_RESTORES_LIMIT_REACHED` when you have used the restores of the day, which your plan sets for applications and databases together. Trying again is useless until the 24-hour window moves on.
- 503 `CLUSTER_MAINTENANCE_TRY_LATER`, during maintenance, and `SNAPSHOTS_UNAVAILABLE` while snapshot storage cannot answer.

Snapshot `Create` can also return 404 `SNAPSHOT_TOO_LARGE`, for an application with more than 10 GB of files, 409 `RESTORE_IN_PROGRESS` and 503 `CLUSTER_MAINTENANCE_TRY_LATER`.

### Realtime

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/realtime-dark.png"><img alt="Live logs and usage from the application" src="https://cdn.squarecloud.app/png/github/band/realtime-light.png" width="100%"></picture></p>

```go
s, err := c.Apps.Realtime(ctx, appID)
if err != nil {
	log.Fatal(err)
}
defer s.Close()
for {
	ev, err := s.Next()
	if err != nil {
		break // The error is io.EOF when the stream ends normally.
	}
	switch ev.Event {
	case "logs":
		fmt.Println(ev.Stream, ev.Line) // Stream is "stdout" or "stderr".
	case "status":
		fmt.Println(ev.Status.CPU) // Status is never nil and holds the full state.
	default: // A "system" or "error" event.
		fmt.Println(ev.Data) // A code such as REALTIME_DISCONNECTED.
	}
}
```

Every event has `Event`, `Data`, which is the text the server sent, and `ID`. When the stream cannot open, `Realtime` returns the error before any event, such as 429 `REALTIME_MAX_CONNECTIONS`. When the connection drops, or the server sends `REALTIME_RECONNECT`, the stream reopens by itself, up to 3 times in a row. A `logs` or `status` event resets that count. The API allows one open per application every 5 seconds, so each reopen waits until at least 5.5 seconds have passed since the previous one. When the reopens run out, `Next` returns `NETWORK_ERROR`. The loop ends when the server closes the stream after its 10-minute limit, after a `REALTIME_DISCONNECTED` event, or when you cancel `ctx`. You can have at most 5 streams open per account and 30 per application.

### GitHub deploys

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/github-dark.png"><img alt="A push on GitHub puts the new version online" src="https://cdn.squarecloud.app/png/github/band/github-light.png" width="100%"></picture></p>

```go
// Deploy each push and published release from a GitHub webhook. SetWebhook
// returns the URL to add on GitHub, or "" after "@" removes the webhook.
url, err := c.Apps.Deploys.SetWebhook(ctx, appID, "ghp_xxx")

// Or deploy through the Square Cloud GitHub App.
repo, err := c.Apps.Deploys.LinkGithubApp(ctx, appID, "octocat/hello-world", "main")
fmt.Println(repo.ID, repo.FullName, repo.Branch)

cur, err := c.Apps.Deploys.Current(ctx, appID) // The zero value when nothing is set up.
err = c.Apps.Deploys.UnlinkGithubApp(ctx, appID)
```

Linking needs the `apps:deploy` scope and a GitHub account connected to Square Cloud, or it returns 403 `GITHUB_NOT_CONNECTED`. Your GitHub account must have the Square Cloud GitHub App installed on the repository, or the call returns 403 `REPOSITORY_NOT_AVAILABLE`. It must also be able to write to the repository, or the call returns 403 `REPOSITORY_PERMISSION_REQUIRED`. A 502 `FAILED_TO_FETCH` means that GitHub did not confirm the branch, and it is safe to try again. When another application, of any account, already deploys from the same repository and branch, the call returns 409 `REPOSITORY_BRANCH_ALREADY_CONFIGURED`. Its `Message` names that application only when it is yours. To link a different repository, unlink first, or the call returns 400 `GIT_ALREADY_CONFIGURED`. Unlinking without a link returns 400 `GIT_NOT_CONFIGURED`. Linking and unlinking share a limit of 3 calls a minute. In a workspace, `Deploys.List` needs the Manager role or higher.

## Errors

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/errors-dark.png"><img alt="One error type, with its code and message" src="https://cdn.squarecloud.app/png/github/band/errors-light.png" width="100%"></picture></p>

Every API, network and local failure is an `*APIError` with these fields:

- `Status`, the HTTP status, or `0` when no response arrived.
- `Code`, such as `APP_NOT_FOUND`.
- `Message`, the server's explanation, or `""` when it sent only a code.
- `Method` and `Path`. `Path` never includes the query string.
- The cause, which `Unwrap()` returns.

When you cancel `ctx`, `errors.Is(err, context.Canceled)` reports true. A few mistakes in the arguments return a plain error instead. They are a nil upload reader, a snapshot link or base URL that cannot be parsed, a value that `encoding/json` cannot encode, and an error from the `io.Writer` given to `DownloadSnapshot`.

```go
_, err := c.Apps.Get(ctx, appID)
var apiErr *squarecloud.APIError
if errors.As(err, &apiErr) && apiErr.Code == squarecloud.CodeMissingScope {
	fmt.Println(apiErr.Message) // Names the scope that the key lacks.
}
```

- When no response arrives, `Status` is `0` and `Code` is `NETWORK_ERROR` or `TIMEOUT`.
- Local checks send nothing and leave `Status` at `0`. They return `FILE_TOO_LARGE`, `INVALID_ID` for an id that is empty, `.` or `..`, and `INVALID_API_KEY` for an empty key.
- A response without a code, such as a proxy page or a failed snapshot download, gets `UNKNOWN_ERROR` with the message `HTTP <status>`. A successful response whose body is not JSON gets `UNKNOWN_ERROR` with the message `Invalid JSON in HTTP <status> response`.
- An API key that is missing, unknown, revoked or expired gets 401 `ACCESS_DENIED`.
- When `Start`, `Stop` or `Restart` cannot act, it returns 409 with a code and no message. The codes are `CONTAINER_ALREADY_STARTED`, `CONTAINER_ALREADY_STOPPED`, `CONTAINER_TEMPORARILY_SUSPENDED` for applications, `CONTAINER_NOT_FOUND`, `CONTAINER_INSUFFICIENT_DISK_SPACE`, `CONTAINER_NETWORK_CONFLICT`, `ACTION_FAILED` and `RESTORE_IN_PROGRESS`. Treat an "already started" or "already stopped" answer as success when that is what you need. A 503 `ACTION_FAILED` means that the server did not hear back in time, so the action may have run anyway. Check the status before you try again.
- `RESTORE_IN_PROGRESS` is 409 while a snapshot restore holds the application or database. Delete, start and stop of applications and databases, application restart and commit, and snapshot `Create` and `Restore` can return it. Database `Update`, `Delete`, `ResetCredentials` and snapshot `Create` also return 409 `UPGRADE_IN_PROGRESS` while the engine is upgraded. A concurrent write to environment variables returns 409 `ENV_BUSY`.
- A successful response whose body reports an error fails too, except a 202, which means `Pending: true` on a snapshot.
- Every `AI.Chat` and `AI.Decide` error follows the OpenAI format, including authentication errors, 429 and 503. `Code` is its lowercase code, such as `access_denied`, `upgrade_required`, `rate_limit_exceeded`, `weekly_limit_reached`, `database_unavailable` or `server_overloaded`, or its type when there is no code.
- `Error()` returns `squarecloud: <METHOD> <path>: HTTP <status> <CODE>: <message>`. It leaves out `HTTP <status>` when the status is `0`, and `: <message>` when the message is empty.
- There is a `Code*` constant for every code that the API documents, checked against the spec in CI, and for the SDK's own codes. The API can add codes, so handle a code you do not know by its HTTP status.

## Retries, timeouts and rate limits

<p align="center"><picture><source media="(prefers-color-scheme: dark)" srcset="https://cdn.squarecloud.app/png/github/band/retries-dark.png"><img alt="A call that waits, tries again and works" src="https://cdn.squarecloud.app/png/github/band/retries-light.png" width="100%"></picture></p>

- **Timeouts.** `WithTimeout`, 30 seconds by default, applies only when `ctx` has no deadline, and one limit covers every attempt of a call. Calls that the API can hold open get at least 2 minutes. They are `Start`, `Stop` and `Restart` of applications and databases, `Databases.Create`, `Databases.ResetCredentials`, whose certificate reset restarts the database, and snapshot `Create` and `Restore`. `AI.Chat` and `AI.Decide` also get at least 2 minutes. The AI answers within 90 seconds or returns 503 `server_overloaded`, which is safe to try again, but the SDK does not retry it. A longer timeout wins over the 2-minute minimum, and `WithTimeout(0)` turns every time limit off. Uploads, `Files.Write` over 1 MiB and `DownloadSnapshot` have no time limit, so cancel `ctx` to stop them. `Realtime` applies the timeout only until the stream opens.
- **Retries.** The SDK repeats a call only when that is safe, up to `WithMaxRetries` times, 2 by default. It waits longer before each new attempt, starting below half a second and doubling up to 8 seconds, with some randomness. It repeats network errors on GET requests, including a response cut off midway, a realtime open, and a snapshot download that has not started. It repeats 503 `ANALYTICS_BUSY` on any request, because the API refused it before doing any work. It repeats 503 `DATABASE_UNAVAILABLE` only on GET requests, because on other methods the change may already have started. The SDK never repeats a timeout or a 429. It does not repeat 503 `SNAPSHOTS_UNAVAILABLE`, for which the API asks you to wait about 30 seconds, or 503 `CLUSTER_MAINTENANCE_TRY_LATER`, which lasts minutes. It does not repeat a 409 from a busy resource either, such as `RESTORE_IN_PROGRESS`, `SNAPSHOT_IN_PROGRESS` or `ENV_BUSY`. You decide when to try those again.
- **Rate limits.** Every account has a limit of requests per minute, set by its plan ([values](https://docs.squarecloud.app/en/api-reference/limitations-and-restrictions)). Going over it, or over the limit of a single operation, returns 429 `RATE_LIMITED` or `KEEP_CALM`. `RATE_LIMITED` can block the account, API key or IP address for about 30 minutes. The network calls and `Account.Snapshots` also use it for their own limits. `Apps.Logs` allows 60 reads a minute across your applications, so follow logs with `Apps.Realtime`. The API does not say when to try again, which is why the SDK never retries a 429.

## Development

```bash
gofmt -l . && go vet ./... && go run honnef.co/go/tools/cmd/staticcheck@v0.8.2 ./...
go test -race -count=1 ./...   # offline, against a local test server only
```

The offline suites (`transport_test.go`, `streams_test.go`, `conformance_test.go`) never reach the API. The live suite runs all 74 operations against the real API:

```bash
SQUARECLOUD_API_KEY=... go test -tags live -run TestLive -count=1 -timeout 30m .
```

> **Warning:** the live suite creates and deletes real resources on the key's account. They are an application, a database and a workspace named `sdk-live-go-<timestamp>`. The suite is skipped without `SQUARECLOUD_API_KEY` and never runs in CI. It spaces its requests 2.1 seconds apart, so run the JS, Python and Go live suites one after another, never at the same time.

## Contributing

Issues and pull requests are welcome at [squarecloudofc/sdk-api-go](https://github.com/squarecloudofc/sdk-api-go).

## License

MIT, see [LICENSE](LICENSE).

## Authors

Maintained by [Square Cloud](https://squarecloud.app).

Contributors:

- João Otávio Stivi ([@JoaoOtavioS](https://github.com/JoaoOtavioS))
- Richard Martins ([@richaardev](https://github.com/richaardev))

<p align="center">
  <a href="https://squarecloud.app/en/signup"><img alt="Square Cloud: all-in-one cloud hosting. Applications, databases, storage, network and AI in one place" src="https://cdn.squarecloud.app/png/github/cover/footer-en.png" width="100%"></a>
</p>
