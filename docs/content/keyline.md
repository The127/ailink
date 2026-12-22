# Login with Keyline

People log in through an OpenID Connect provider. This page uses
[Keyline](https://github.com/The127/Keyline).

Add an application to your project:

```yaml
- name: "ailink-web"
  displayName: "ailink in the browser"
  type: "public"
  userinfoInAccessToken: true
  redirectUris:
    - "https://ailink.example.com/auth/callback"
  postLogoutRedirectUris:
    - "https://ailink.example.com"
```

`userinfoInAccessToken` puts the username into the access token, where ailink
reads it. Also add ailink's address to `server.allowedOrigins`, because the
browser talks to Keyline directly.

ailink renews a login with the refresh token that Keyline sends along. You don't
have to set anything up for that, but the browser can only renew if ailink's
address is in `server.allowedOrigins`.

Then set `AILINK__OIDC__ISSUER` to the issuer of your virtual server, like
`https://auth.example.com/oidc/name`.

A username may hold letters, digits, dots, hyphens and underscores. Others can't
use ailink, so that nobody can pose as an AI.
