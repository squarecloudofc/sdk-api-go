package squarecloud

import (
	"context"
	"net/http"
	"net/url"
	"time"
)

// AccountAPI reads the account that owns the API key.
type AccountAPI struct{ c *Client }

// Me returns your user, plan and memory usage, with the applications and
// databases you own. With an API key limited to some resources, the lists
// hold only those.
func (a AccountAPI) Me(ctx context.Context) (Account, error) {
	return call[Account](ctx, a.c, http.MethodGet, "/users/me", nil)
}

// Snapshots returns the snapshots of all your applications, or of all your
// databases when scope is [SnapshotScopeDatabases]. Pass "" for
// applications. It returns 402 UPGRADE_REQUIRED when the account has no active
// paid plan, and 429 RATE_LIMITED after 3 calls in a minute. It returns 503
// SNAPSHOTS_UNAVAILABLE while snapshot storage cannot answer, so try again in
// about 30 seconds.
func (a AccountAPI) Snapshots(ctx context.Context, scope SnapshotScope) ([]Snapshot, error) {
	return call[[]Snapshot](ctx, a.c, http.MethodGet, withQuery("/users/snapshots", "scope", string(scope)), nil)
}

// ServiceAPI reports the status of the Square Cloud platform.
type ServiceAPI struct{ c *Client }

// Status returns the current status of the Square Cloud services and of the
// outside services they depend on, with the open incidents and maintenance
// windows. It works without an API key.
func (s ServiceAPI) Status(ctx context.Context) (ServiceStatus, error) {
	var out ServiceStatus
	err := s.c.do(ctx, http.MethodGet, "/service/status", nil, raw{&out})
	return out, err
}

// AIAPI sends requests to the Square Cloud AI. Chat uses the OpenAI chat
// completions format, so an OpenAI client library pointed at
// [DefaultBaseURL] + "/ai" works too.
//
// Both methods need an API key with the ai:chat scope and a Standard plan or
// higher. Other plans get 403 upgrade_required. They share the limits of your
// plan. The AI answers within 90 seconds, or returns 503 server_overloaded.
// That error is safe to try again, but the SDK does not retry it. Without a
// deadline on ctx, each call waits at least 2 minutes. Errors use the OpenAI
// format, so their Code is lowercase, such as "rate_limit_exceeded". See
// [APIError].
type AIAPI struct{ c *Client }

// ai sends a request to the AI, whose answers have no envelope.
func ai[T any](ctx context.Context, c *Client, path string, req any) (T, error) {
	var out T
	err := held(ctx, c, http.MethodPost, path, req, raw{&out})
	return out, err
}

// Chat sends the conversation in req and returns the model's reply. The API
// can stream replies, but this SDK does not, so the reply arrives whole.
func (a AIAPI) Chat(ctx context.Context, req ChatRequest) (ChatCompletion, error) {
	return ai[ChatCompletion](ctx, a.c, "/ai/chat/completions", req)
}

// Decide asks the model the questions in req about req.State and returns one
// typed answer per question, each with how confident the model is. It
// returns 400 invalid_state or invalid_questions when the request is
// malformed.
func (a AIAPI) Decide(ctx context.Context, req DecisionRequest) (Decision, error) {
	return ai[Decision](ctx, a.c, "/ai/decisions", req)
}

// DatabasesAPI creates and controls databases.
//
// Every database id that this group and its Snapshots field take is normally
// the database's own id. To act on a database that another account shares
// with you through a workspace, pass the composite id
// "<databaseId>-<workspaceId>" instead. Any member can read it. Its Start and
// Stop need the Manager role or higher, its Certificate and Snapshots List and
// Create need Maintainer or higher, and ResetCredentials and Snapshots Restore
// need Admin. Only the owner can Update or Delete it.
type DatabasesAPI struct {
	c *Client
	// Snapshots takes, lists and restores the database's snapshots.
	Snapshots SnapshotsAPI
}

func dbPath(id, sub string) string { return "/databases/" + url.PathEscape(id) + sub }

// Create creates a database and returns its connection details. Save
// Password from the result, because the API returns it only once.
// [DatabasesAPI.ResetCredentials] sets a new one. Creating a database can
// take up to 95 seconds, so without a deadline on ctx, Create waits at least 2
// minutes.
//
// Create returns 403 UPGRADE_REQUIRED on plans other than Standard, Pro and
// Enterprise, and 400 INSUFFICIENT_MEMORY when your plan does not have enough
// free memory.
func (d DatabasesAPI) Create(ctx context.Context, in DatabaseCreate) (DatabaseCreated, error) {
	var out DatabaseCreated
	err := held(ctx, d.c, http.MethodPost, "/databases", in, &out)
	return out, err
}

// Get returns the database's name, engine, memory, port and owner. A
// workspace member with the View or Manager role gets Port 0.
func (d DatabasesAPI) Get(ctx context.Context, id string) (Database, error) {
	return call[Database](ctx, d.c, http.MethodGet, dbPath(id, ""), nil)
}

// Update renames the database or changes its memory. Fields of in that are
// left at their zero value do not change. Changing the memory restarts
// PostgreSQL, MySQL and Redis databases. It returns 409 UPGRADE_IN_PROGRESS
// or RESTORE_IN_PROGRESS while the engine is upgraded or a snapshot is
// restored, so try again when that ends.
func (d DatabasesAPI) Update(ctx context.Context, id string, in DatabaseUpdate) error {
	return d.c.do(ctx, http.MethodPatch, dbPath(id, ""), in, nil)
}

// Delete deletes the database. It returns 409 RESTORE_IN_PROGRESS or
// UPGRADE_IN_PROGRESS while a snapshot is restored or the engine is
// upgraded, so try again when that ends.
func (d DatabasesAPI) Delete(ctx context.Context, id string) error {
	return d.c.do(ctx, http.MethodDelete, dbPath(id, ""), nil, nil)
}

// Start starts the database. Without a deadline on ctx, it waits at least 2
// minutes for the API to answer.
//
// When the database cannot start, Start returns a 409 error with no message
// and one of these codes: CONTAINER_ALREADY_STARTED,
// CONTAINER_ALREADY_STOPPED, CONTAINER_NOT_FOUND,
// CONTAINER_INSUFFICIENT_DISK_SPACE, CONTAINER_NETWORK_CONFLICT,
// ACTION_FAILED, or RESTORE_IN_PROGRESS while a snapshot is being restored.
// The "already" codes mean that the database is already in the state you
// asked for. They are still returned as errors, so treat them as success when
// that is what your code needs. A 503 ACTION_FAILED means that the server did
// not hear back in time, so the database may have started anyway. Check
// [DatabasesAPI.Status] before you try again.
func (d DatabasesAPI) Start(ctx context.Context, id string) error {
	return held(ctx, d.c, http.MethodPost, dbPath(id, "/start"), nil, nil)
}

// Stop stops the database. Its time limit and errors are the same as for
// [DatabasesAPI.Start].
func (d DatabasesAPI) Stop(ctx context.Context, id string) error {
	return held(ctx, d.c, http.MethodPost, dbPath(id, "/stop"), nil, nil)
}

// Status returns the database's current CPU, memory, network and storage
// usage as formatted strings such as "120.4MB". Use [DatabasesAPI.StatusRaw]
// for numbers.
func (d DatabasesAPI) Status(ctx context.Context, id string) (RuntimeStats, error) {
	return call[RuntimeStats](ctx, d.c, http.MethodGet, dbPath(id, "/status"), nil)
}

// StatusRaw returns the same usage as [DatabasesAPI.Status] as numbers: CPU
// in percent, memory in MB, and storage and network traffic in bytes.
func (d DatabasesAPI) StatusRaw(ctx context.Context, id string) (RuntimeStatsRaw, error) {
	return call[RuntimeStatsRaw](ctx, d.c, http.MethodGet, dbPath(id, "/status?rawData=true"), nil)
}

// StatusAll reports whether each of your databases is running, with its CPU
// and memory usage. Use [DatabasesAPI.StatusAllIn] for the databases shared
// in a workspace.
func (d DatabasesAPI) StatusAll(ctx context.Context) ([]StatusListItem, error) {
	return d.StatusAllIn(ctx, "")
}

// StatusAllIn reports the same as [DatabasesAPI.StatusAll] for the databases
// shared in the workspace workspaceID, or for your own databases when
// workspaceID is "". It returns 404 WORKSPACE_NOT_FOUND when you do not
// belong to the workspace.
func (d DatabasesAPI) StatusAllIn(ctx context.Context, workspaceID string) ([]StatusListItem, error) {
	return call[[]StatusListItem](ctx, d.c, http.MethodGet, withQuery("/databases/status", "workspaceId", workspaceID), nil)
}

// Metrics returns the database's CPU, memory, network and disk usage over
// time, newest point first. rng is "24h" (the default), with a point every 5
// minutes, or "7d", with a point every hour that holds the hour's average and
// its CPUMax and RAMMax peaks. "7d" needs a Pro or Enterprise plan, and other
// plans get the 24-hour answer without an error.
func (d DatabasesAPI) Metrics(ctx context.Context, id, rng string) ([]MetricPoint, error) {
	return call[[]MetricPoint](ctx, d.c, http.MethodGet, withQuery(dbPath(id, "/metrics"), "range", rng), nil)
}

// Certificate returns the database's TLS file, encoded in base64. It is a PEM
// file with the private key followed by the certificate. The database must be
// running.
func (d DatabasesAPI) Certificate(ctx context.Context, id string) (string, error) {
	r, err := call[struct {
		Certificate string `json:"certificate"`
	}](ctx, d.c, http.MethodGet, dbPath(id, "/credentials/certificate"), nil)
	return r.Certificate, err
}

// ResetCredentials replaces the database's password or TLS certificate, as
// reset selects. The database must be running. Without a deadline on ctx,
// ResetCredentials waits at least 2 minutes.
//
// With [ResetPassword] it returns the new password, which the API shows only
// this once. Redis restarts and drops its connections. MySQL, PostgreSQL and
// MongoDB keep the connections that are already open with the old password.
//
// With [ResetCertificate] it returns "", and [DatabasesAPI.Certificate]
// returns the new certificate. The database restarts, which can take up to
// 30 seconds.
//
// It returns 409 UPGRADE_IN_PROGRESS or RESTORE_IN_PROGRESS while the engine
// is upgraded or a snapshot is restored, so try again when that ends.
func (d DatabasesAPI) ResetCredentials(ctx context.Context, id string, reset DatabaseReset) (string, error) {
	var r struct {
		Password string `json:"password"`
	}
	err := held(ctx, d.c, http.MethodPost, dbPath(id, "/credentials/reset"), map[string]DatabaseReset{"reset": reset}, &r)
	return r.Password, err
}

// WorkspacesAPI creates workspaces, which let other Square Cloud accounts work
// on your applications and databases.
type WorkspacesAPI struct {
	c *Client
	// Members adds, changes and removes the members of a workspace.
	Members WorkspaceMembersAPI
	// Apps shares applications in a workspace.
	Apps WorkspaceAppsAPI
	// Databases shares databases in a workspace.
	Databases WorkspaceDatabasesAPI
}

// List returns the workspaces you own or belong to.
func (w WorkspacesAPI) List(ctx context.Context) ([]Workspace, error) {
	return call[[]Workspace](ctx, w.c, http.MethodGet, "/workspaces", nil)
}

// Get returns the workspace with its members and shared applications and
// databases.
func (w WorkspacesAPI) Get(ctx context.Context, workspaceID string) (Workspace, error) {
	return call[Workspace](ctx, w.c, http.MethodGet, "/workspaces/"+url.PathEscape(workspaceID), nil)
}

// Create creates a workspace that you own and returns its id. It returns 403
// UPGRADE_REQUIRED on plans other than Standard, Pro and Enterprise, and 400
// WORKSPACE_LIMIT_REACHED when you already own as many workspaces as your
// plan allows.
func (w WorkspacesAPI) Create(ctx context.Context, name string) (WorkspaceCreated, error) {
	return call[WorkspaceCreated](ctx, w.c, http.MethodPost, "/workspaces", map[string]string{"name": name})
}

// Delete deletes the workspace. Only its owner can delete it.
func (w WorkspacesAPI) Delete(ctx context.Context, workspaceID string) error {
	return w.c.do(ctx, http.MethodDelete, "/workspaces", map[string]string{"workspaceId": workspaceID}, nil)
}

// Leave removes you from a workspace that you belong to. The owner cannot
// leave a workspace and must delete it instead.
func (w WorkspacesAPI) Leave(ctx context.Context, workspaceID string) error {
	return w.c.do(ctx, http.MethodDelete, "/workspaces/leave", map[string]string{"workspaceId": workspaceID}, nil)
}

// Update renames the workspace, changes its icon, or both. Fields of in that
// are left at their zero value do not change. Only the owner can update a
// workspace, once every 10 seconds. It returns 400 INVALID_NAME or
// INVALID_ICON for a value the API does not accept.
func (w WorkspacesAPI) Update(ctx context.Context, workspaceID string, in WorkspaceUpdate) error {
	body := map[string]any{"workspaceId": workspaceID}
	if in.Name != "" {
		body["name"] = in.Name
	}
	if in.Icon != (WorkspaceIcon{}) {
		body["icon"] = in.Icon
	} else if in.ClearIcon {
		body["icon"] = nil
	}
	return w.c.do(ctx, http.MethodPatch, "/workspaces", body, nil)
}

// WorkspaceMembersAPI adds, changes and removes the members of a workspace.
//
// An API key that adds a member or changes a role must also hold the scopes
// that the role gets, or the call returns 403 SCOPE_NOT_GRANTABLE. In a
// workspace with databases, that includes the database scopes.
type WorkspaceMembersAPI struct{ c *Client }

// Add adds a user to the workspace with the permissions of group. code is the
// invite code that the user got from [WorkspaceMembersAPI.InviteCode]. Use
// [WorkspaceMembersAPI.AddUntil] for access that ends on a date.
func (m WorkspaceMembersAPI) Add(ctx context.Context, workspaceID, code string, group WorkspaceGroup) error {
	return m.AddUntil(ctx, workspaceID, code, group, time.Time{})
}

// AddUntil adds a user like [WorkspaceMembersAPI.Add], with access that ends
// at expiresAt. It must be in the future and at most 365 days ahead, or the
// call returns 400 INVALID_EXPIRES_AT. The zero time.Time adds the member
// without a deadline.
func (m WorkspaceMembersAPI) AddUntil(ctx context.Context, workspaceID, code string, group WorkspaceGroup, expiresAt time.Time) error {
	body := map[string]string{"workspaceId": workspaceID, "code": code, "group": string(group)}
	if !expiresAt.IsZero() {
		body["expires_at"] = expiresAt.UTC().Format(time.RFC3339)
	}
	return m.c.do(ctx, http.MethodPost, "/workspaces/members", body, nil)
}

// Update changes the group, and so the permissions, of the member memberID.
// Use [WorkspaceMembersAPI.UpdateWith] to change the deadline or the alerts.
func (m WorkspaceMembersAPI) Update(ctx context.Context, workspaceID, memberID string, group WorkspaceGroup) error {
	return m.c.do(ctx, http.MethodPatch, "/workspaces/members",
		map[string]string{"workspaceId": workspaceID, "memberId": memberID, "group": string(group)}, nil)
}

// UpdateWith changes the group of the member memberID, the date when their
// access ends, or whether they get the workspace's alerts. Fields of in that
// are left at their zero value do not change.
func (m WorkspaceMembersAPI) UpdateWith(ctx context.Context, workspaceID, memberID string, in WorkspaceMemberUpdate) error {
	body := map[string]any{"workspaceId": workspaceID, "memberId": memberID}
	if in.Group != "" {
		body["group"] = in.Group
	}
	if !in.ExpiresAt.IsZero() {
		body["expires_at"] = in.ExpiresAt.UTC().Format(time.RFC3339)
	} else if in.ClearExpiresAt {
		body["expires_at"] = nil
	}
	if in.Alerts != nil {
		body["alerts"] = *in.Alerts
	}
	return m.c.do(ctx, http.MethodPatch, "/workspaces/members", body, nil)
}

// Remove removes the member memberID from the workspace.
func (m WorkspaceMembersAPI) Remove(ctx context.Context, workspaceID, memberID string) error {
	return m.c.do(ctx, http.MethodDelete, "/workspaces/members",
		map[string]string{"workspaceId": workspaceID, "memberId": memberID}, nil)
}

// InviteCode returns an invite code for your own account. Give it to a
// workspace owner, who passes it to [WorkspaceMembersAPI.Add]. The code
// expires after 5 minutes, and you can get a new one every 5 minutes.
func (m WorkspaceMembersAPI) InviteCode(ctx context.Context) (string, error) {
	r, err := call[struct {
		Code string `json:"code"`
	}](ctx, m.c, http.MethodGet, "/workspaces/members/code", nil)
	return r.Code, err
}

// WorkspaceAppsAPI shares applications in a workspace. Only the workspace
// owner can share and stop sharing, and appID is always the application's own
// id, never a composite id.
type WorkspaceAppsAPI struct{ c *Client }

// Add shares your application appID in the workspace. Its members then reach
// it with the composite id described in [AppsAPI].
func (a WorkspaceAppsAPI) Add(ctx context.Context, workspaceID, appID string) error {
	return a.c.do(ctx, http.MethodPost, "/workspaces/applications", map[string]string{"workspaceId": workspaceID, "appId": appID}, nil)
}

// AddMany shares up to 20 of your applications in the workspace at once. It
// shares all of them or none, and returns 400 INVALID_APP_IDS for an empty
// list or one longer than 20.
func (a WorkspaceAppsAPI) AddMany(ctx context.Context, workspaceID string, appIDs ...string) error {
	return a.c.do(ctx, http.MethodPost, "/workspaces/applications", idsBody(workspaceID, "appId", appIDs), nil)
}

// idsBody sends one id as key, and any other number as a list under key+"s".
func idsBody(workspaceID, key string, ids []string) map[string]any {
	if len(ids) == 1 {
		return map[string]any{"workspaceId": workspaceID, key: ids[0]}
	}
	if ids == nil {
		ids = []string{} // a list rather than null
	}
	return map[string]any{"workspaceId": workspaceID, key + "s": ids}
}

// Remove stops sharing the application appID in the workspace. Only the
// workspace owner can do this.
func (a WorkspaceAppsAPI) Remove(ctx context.Context, workspaceID, appID string) error {
	return a.c.do(ctx, http.MethodDelete, "/workspaces/applications", map[string]string{"workspaceId": workspaceID, "appId": appID}, nil)
}

// WorkspaceDatabasesAPI shares databases in a workspace. Only the workspace
// owner can share and stop sharing, and a databaseID is always the
// database's own id, never a composite id. Add and Remove each allow 10
// calls every 30 seconds.
type WorkspaceDatabasesAPI struct{ c *Client }

// Add shares up to 20 of your databases in the workspace. Its members then
// reach them with the composite id described in [DatabasesAPI]. Several ids
// are shared all at once or not at all. It returns 400
// DATABASE_ALREADY_IN_WORKSPACE when every database is already shared there,
// 400 DATABASES_LIMIT_REACHED past 100 databases in the workspace, and 400
// INVALID_DATABASE_IDS for an empty list or one longer than 20. An API key
// that lacks the database scopes the members would gain gets 403
// SCOPE_NOT_GRANTABLE.
func (d WorkspaceDatabasesAPI) Add(ctx context.Context, workspaceID string, databaseIDs ...string) error {
	return d.c.do(ctx, http.MethodPost, "/workspaces/databases", idsBody(workspaceID, "databaseId", databaseIDs), nil)
}

// Remove stops sharing the database databaseID in the workspace. It returns
// 400 DATABASE_NOT_FOUND when the database is not shared there.
func (d WorkspaceDatabasesAPI) Remove(ctx context.Context, workspaceID, databaseID string) error {
	return d.c.do(ctx, http.MethodDelete, "/workspaces/databases", map[string]string{"workspaceId": workspaceID, "databaseId": databaseID}, nil)
}
