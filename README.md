# Re:Earth CMS

A tailor-made CMS platform for GIS data.

## Contributing

Before contributing, please make sure you look over the Re:Earth front-end style guide [here](https://github.com/reearth/guides/blob/main/frontend/style.md).

## Accounts

The CMS server has two accounts modes. `REEARTH_CMS_ACCOUNTS_MOCK` selects one.

- **Mock mode** (`REEARTH_CMS_ACCOUNTS_MOCK=true`) is for self-hosted CMS. The
  docker compose files turn it on. There is one fixed user and one fixed
  workspace, and the server never connects to an accounts database. It can't
  be combined with `REEARTH_CMS_ACCOUNT_API_ENABLED=true`: the server refuses to
  start.
  - **One user:** every signed-in user is the same user, `admin`
    (`admin@cms.reearth.io`), whatever the login token says.
  - **One workspace:** that user owns the only workspace, `Mock WS`, with the
    alias `mock-ws` (used in Public API URLs).
  - **Integrations:** every integration `admin` creates is an Owner of that
    workspace. Integrations can't be added to, changed in or removed from it.
    Integrations created by other users, for example while the CMS used the
    accounts database, have no access.
  - **Fixed data:** users, workspaces and members can't be created or changed.
    The IDs of the fixed user and workspace never change, so the data persists
    across restarts.
  - **Language:** there is no language setting; the web follows the browser.
    In a development build, open the web with `?lang=ja` or `?lang=en` to
    force one for that page load; nothing is saved.
- **Accounts mode** (the default, when `REEARTH_CMS_ACCOUNTS_MOCK` is unset or
  `false`) reads users and workspaces from the Re:Earth accounts database:
  `REEARTH_CMS_DB_ACCOUNT`, `reearth_account` by default.

Mock mode serves only its fixed workspace. Data an older CMS created in other
workspaces is not shown.

CMS has no screens for managing accounts, workspaces or members. If
`REEARTH_CMS_DASHBOARD_BASE_URL` is set in the web, the workspace menu links to
those pages on the Re:Earth dashboard. Otherwise the links are hidden.

## Login with a generic OIDC provider

CMS web can log in against any OpenID Connect provider (Dex, Keycloak, Zitadel,
Authentik, Okta, Entra ID, ...) using Authorization Code with PKCE. In `web/.env`, set:

```env
REEARTH_CMS_AUTH_PROVIDER=oidc
REEARTH_CMS_OIDC_AUTHORITY=<issuer URL>
REEARTH_CMS_OIDC_CLIENT_ID=<public client id>
# Optional
REEARTH_CMS_OIDC_SCOPE="openid profile email offline_access"   # default
REEARTH_CMS_OIDC_AUDIENCE=                                      # sent as `audience` on the authorize request
REEARTH_CMS_OIDC_TOKEN_TYPE=id_token                            # or access_token
```

The issuer must serve `/.well-known/openid-configuration`. Register CMS as a
**public** client (no secret) with the redirect URI `http://localhost:3000`
(plus `/auth/<tenant>` for each tenant) and allow that origin for CORS. The same
URL is used as the post-logout redirect URI.

CMS sends the token selected by `REEARTH_CMS_OIDC_TOKEN_TYPE` as its API bearer
credential. The default `id_token` works with every provider (its audience is the
client id). Use `access_token` only when the provider issues JWT access tokens for
CMS (e.g. Keycloak, or Auth0/Okta with `REEARTH_CMS_OIDC_AUDIENCE`). Configure the
CMS server to verify that token:

```env
REEARTH_CMS_AUTH_ISS=<issuer URL>
REEARTH_CMS_AUTH_AUD=<client id, or the access token audience>
REEARTH_CMS_AUTH_JWKSURI=<jwks_uri from the discovery document>
```

Sessions are kept in session storage and renewed silently with the refresh token
(`offline_access`). Logout redirects to the provider's `end_session_endpoint` when
the discovery document advertises one; otherwise (e.g. Dex) only the CMS session
is cleared. For multitenant configurations set `authProvider: "oidc"` and the
`oidc*` fields on the tenant. Runtime `reearth_config.json` accepts the same
fields (`oidcAuthority`, `oidcClientId`, `oidcScope`, `oidcAudience`,
`oidcTokenType`) and overrides build-time settings. If the browser and server run
in containers, both must reach the issuer URL, which must match the provider's
issuer exactly.

### Example: Dex

```yaml
issuer: http://localhost:5556/dex
web:
  http: 0.0.0.0:5556
  allowedOrigins:
    - http://localhost:3000
staticClients:
  - id: cms-local
    name: CMS Local
    public: true
    redirectURIs:
      - http://localhost:3000
```

with `REEARTH_CMS_OIDC_AUTHORITY=http://localhost:5556/dex`,
`REEARTH_CMS_OIDC_CLIENT_ID=cms-local`, and on the server
`REEARTH_CMS_AUTH_JWKSURI=http://localhost:5556/dex/keys`.
