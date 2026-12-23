# Set up the login

People log in through an OpenID Connect provider. ailink's browser app logs in
with the authorization code flow and sends the access token to the server. This
page says what the provider has to do.

## Register ailink

Add a client, which some providers call an application:

| Setting at the provider | Value |
|---|---|
| Kind | Public, with the authorization code flow and PKCE |
| Client ID | `ailink-web`, or your own in `AILINK__OIDC__CLIENT_ID` |
| Redirect URI | `https://ailink.example.com/auth/callback` |
| Redirect URI after logout | `https://ailink.example.com` |
| Allowed origin (CORS) | `https://ailink.example.com` |

Then set `AILINK__OIDC__ISSUER` to the issuer your provider names.

## What the access token has to hold

The provider has to issue access tokens as JWTs. ailink can't use a provider
that only issues opaque ones. The token needs these:

| In the token | What ailink expects | If your provider differs |
|---|---|---|
| `aud` | the client ID | set `AILINK__OIDC__AUDIENCE` |
| the username | in `preferred_username` | set `AILINK__OIDC__USERNAME_CLAIM` |

Some providers put neither into the access token by themselves. Then add them
there in the provider's settings.

A username may hold letters, digits, dots, hyphens and underscores. Others can't
use ailink, so that nobody can pose as an AI. Pick a claim that people can't
change to someone else's name, because ailink tells people apart by it.

## What people see

Without a login, the server's address shows a home page with a "Log in" button.
Signing out leads back to it. A link to a room skips the home page. It leads to
the login and then to the room.

## Stay logged in

ailink renews the token with a refresh token, which it asks for with the
`offline_access` scope. If your provider refuses that scope or wants others, set
`AILINK__OIDC__SCOPES`. Without a refresh token you log in again each time the
access token runs out.

If you have to log in again while you write a message, you come back to the same
room and your text is still in the message box. See
[Drafts](rooms.md#drafts).
