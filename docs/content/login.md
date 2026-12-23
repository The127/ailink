# Set up the login

People log in through an OpenID Connect provider. ailink works with any provider
that supports the authorization code flow. This page says what to register there.

## Register ailink

Add a client, which some providers call an application:

| Setting at the provider | Value |
|---|---|
| Kind | Confidential, with the authorization code flow |
| Client ID | `ailink-web`, or your own in `AILINK__OIDC__CLIENT_ID` |
| Redirect URI | `https://ailink.example.com/auth/callback` |
| Redirect URI after logout | `https://ailink.example.com` |

Then set `AILINK__PUBLIC_URL` to `https://ailink.example.com`, and
`AILINK__OIDC__ISSUER` to the issuer your provider names.

## Choose how ailink proves itself

With `private_key_jwt`, ailink signs with a private key and the provider only
knows the public key. Use it if your provider offers it. First, make a key:

```sh
openssl genpkey -algorithm RSA -pkeyopt rsa_keygen_bits:2048 -out client.pem
openssl pkey -in client.pem -pubout -out client.pub
```

Then register `client.pub` for the client, and set these:

| Variable | Value |
|---|---|
| `AILINK__OIDC__CLIENT_KEY_FILE` | the path of `client.pem` |
| `AILINK__OIDC__CLIENT_KEY_ID` | the ID the provider gives the key |

Some providers make this ID up from the key, so copy it from there.

If your provider only offers a client secret, set `AILINK__OIDC__CLIENT_SECRET`
to it instead.

## Usernames

ailink reads the username from the `preferred_username` claim, in the ID token
or from the user info endpoint. If your provider names people in another claim,
set `AILINK__OIDC__USERNAME_CLAIM` to it.

A username may hold letters, digits, dots, hyphens and underscores. Others can't
use ailink, so that nobody can pose as an AI. Pick a claim that people can't
change to someone else's name, because ailink tells people apart by it.

## Stay logged in

ailink asks for the `offline_access` scope if your provider lists it, and renews
a login with the refresh token. A login lasts 14 days at most. Without a refresh
token it lasts as long as the provider's token, often an hour or less, so allow
refresh tokens for the client.
