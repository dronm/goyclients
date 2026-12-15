# YClients JWT authentication

Reviewed December 15, 2026 against the [migration announcement](https://support.yclients.ru/1039--obnovlyaem-pravila-dostupa-k-api-vnedryaem-jwt)
and the [official REST reference](https://developers.yclients.ru/ru/).
YClients schedules the legacy partner token cutoff for **January 25, 2027**.
The announcement specifies the new origin and credentials. The REST introduction
still describes legacy login. No migration-specific path or version change was
identified, so the client retains `/api/v1` and `Accept: application/vnd.yclients.v2+json`.
Check each operation against a connected test branch before rollout.

## Choose credentials

| Credential | Where to issue it | What to use it for |
| --- | --- | --- |
| Partner JWT | Developer account → API-токены | Public operations as the partner, such as online availability |
| Application JWT | Мои приложения → selected application → API-токены | Private data and operations under the application's permissions in each connected branch |

Save the value immediately in protected storage. It appears once. YClients allows
up to ten account tokens and ten per application, with a stated combined limit of 100.
Issue separate credentials for different trust boundaries. Connect the application
to every target branch and check its grants there. For example, request client
read/search and appointment read access for a lookup workflow. Add client creation,
appointment creation, editing or cancellation only when needed. A payment workflow
also needs appropriate visit, sale, cashdesk and financial transaction rights.
These describe capabilities. Confirm the actual permission labels in YClients.
Grants can change while the JWT remains the same.

Both types use a single `Authorization: Bearer <jwt>` header. YClients enforces
the distinction. The SDK does not infer permissions from a company ID, a URL
or unverified token claims. Use separate clients when a workflow needs both.

## Migrate the client factory

The old login flow can remain in production during transition.

```go
client := goyclients.NewYClients(partnerToken, httpClient)
err := client.Auth(&goyclients.Auth{
	Login:    login,
	Password: password,
})
if err != nil {
	return err
}
```

For that private workflow, replace the entire block with the following.

```go
client, err := goyclients.NewYClientsWithJWT(applicationJWT, httpClient)
if err != nil {
	return err
}
_, err = client.NewRecordAPI(companyID).GetContext(ctx, &goyclients.RecordFilter{Count: 1})
if err != nil {
	return err
}
```

If you previously assigned `client.User.UserToken = userToken`, replace both
the constructor and assignment with the same JWT constructor. Remove the login
timer, password, cached user token and checks for a populated user token from
that workflow. Keep branch IDs. Retain external signing credentials separately.
For public operations, use a partner JWT.

```go
public, err := goyclients.NewYClientsWithJWT(partnerJWT, httpClient)
if err != nil {
	return err
}
_, err = public.NewAvailabilityAPI(companyID).Services(ctx, nil, 0, time.Time{})
if err != nil {
	return err
}
```

Pass the raw token without a Bearer prefix. The default JWT origin is
`https://partner-api.yclients.ru`. To configure a trusted HTTPS origin, use
`goyclients.NewYClientsWithJWTAndBaseURL(token, httpClient, origin)`.
Pass an origin without a path, query, fragment or embedded credentials.
A nil client uses a ten-second timeout. A supplied HTTPClient retains its
transport and rate limiter. Standard HTTP clients are copied to block redirects.
Custom Do implementations must enforce this policy, honor context, avoid
credential logging and disable unsafe retries. Set timeouts on custom clients.

All endpoint families share the same request path. The legacy constructors
retain their original credentials and defaults. Legacy online discovery and
login omit the user component. Private booking operations accept JWT directly.
Keep exported fields fixed after construction, particularly HTTPClient, which
holds the per-client origin and credential state. Construct independent clients
instead of shallow-copying one. Auth and legacy credential fields are incompatible
with JWT mode. IsDebug is retained for source compatibility. Request dumps and
raw provider messages are suppressed. SendRequest now also reports ambiguous
writes and rejects redirects with standard clients. Its legacy 401 and 403
sentinels, explicit null handling and unrestricted response size remain.

## Monitor expiry

```go
expiresAt, err := client.TokenExpiresAt()
if err != nil {
	return err
}
expired, err := client.TokenExpired()
if err != nil {
	return err
}
soon, err := client.TokenExpiresWithin(30 * 24 * time.Hour)
if err != nil {
	return err
}
if expired || soon {
	log.Printf("YClients credential expires at %s", expiresAt.Format(time.RFC3339))
}
```

These local checks use UTC and integer Unix seconds in exp. Expiry is inclusive.
A negative window returns an error. Keep clocks synchronized. Constructors and
SetJWT reject expired credentials. To inspect an expired value before startup,
use `goyclients.DecodeJWTExpiration(token)`. The decoder checks compact JWT
structure, a declared signing algorithm and expiration. **It does not verify
the signature, issuer, audience, revocation or permissions.** Treat the result
as scheduling information only. YClients limits lifetime to one year.
The library never derives a new expiration from the issue date.

## Replace credentials across servers

For a later expiration, issue a fresh JWT in the developer console ahead of
time. Test it with a read-only method in each relevant branch. Publish it to
your secret store as a new version. Each API process and worker should load
the latest version and run the following.

```go
if err := client.SetJWT(newToken); err != nil {
	return err
}
```

SetJWT atomically switches one client. Failed local validation preserves the
previous value. A structurally valid but unauthorized JWT can still be installed.
In-flight requests may use the previous snapshot. Track acknowledgments by version,
drain old requests and revoke the previous token after the rollout. Keep one
coordinator for changes and prevent stale events from reinstalling older versions.
Restarting processes must load the current persisted version. Storage, notifications
and coordination belong to the application.

**Signed replacement has different operational consequences.** YClients says
an integration can replace a JWT using a signing secret. The old value stops
working immediately and the original expiration stays in force. This cannot
extend service beyond that date. SetJWT performs no remote replacement or
revocation. The public material reviewed did not establish the endpoint,
request format, signing algorithm, secret provisioning, separate procedures
for the two types or an API for issuing a fresh lifetime. Ask YClients for the
contract before automating this step. Never assume the JWT is a signing key.

The announcement retains legacy partner tokens for request signatures.
No method in this archive implements separate request signing. Preserve any
external signature workflow and its legacy secret until its specific contract
changes. The announcement does not enumerate those operations or establish that
the partner token doubles as the JWT replacement secret.

## Handle errors

Check `goyclients.IsOutcomeUnknown(err)` first for writes. Reconcile the original
appointment or payment before considering another attempt. The SDK never
automatically resubmits an operation. Use errors.Is for the following sentinels
and errors.As with `var api *goyclients.APIError` and `&api` for HTTP status.

| Match | Action |
| --- | --- |
| ErrAuthMode | Check constructor, login calls and mixed credentials |
| ErrTokenExpired | Replace the locally expired JWT |
| ErrMissingExpiration | Obtain a token with exp |
| ErrInvalidToken | Check local format or explicit invalid_token challenge. Verify possible revocation in the console |
| ErrUnauthorized | HTTP 401. Check credentials and clock |
| ErrInsufficientScope | Explicit insufficient_scope challenge on HTTP 403. Review grants |
| ErrForbidden | HTTP 403. Check branch connection and grants independently |
| ErrRateLimited | HTTP 429. Respect RetryAfter where available and adjust the shared limiter |
| Other APIError | Inspect StatusCode and reconcile the operation as appropriate |

The two explicit [Bearer challenges](https://www.rfc-editor.org/rfc/rfc6750#section-3.1)
are recognized if supplied. They also match the broader 401 or 403 sentinel.
YClients has not documented a reliable distinction in the reviewed material
between revocation and other 401s, or missing branch access and other 403s.
Avoid inferring those causes from localized messages. Keep raw metadata,
transport errors, URLs, credentials and request bodies out of logs.

## Verification

Default tests use local fixtures. To exercise read-only calls explicitly, set
COMPANY_ID and either or both of YCLIENTS_PARTNER_JWT and YCLIENTS_APPLICATION_JWT
in the environment. Run `go test -tags yclients_jwt -run '^TestJWTLive$' -count=1 -v ./...`.
The partner check reads online services. The application check lists one record.
Missing tokens skip their respective checks. The existing legacy integration
and catalog suites retain their separate build tags.
