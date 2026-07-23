# v1 auth is web Session cookies, not official OAuth

A rich home Timeline with media (needed for the nicest Reader UI) is practical today via X web GraphQL using `auth_token` + `ct0`. Official OAuth/API v2 is supported but thinner. We accept ToS/ban and session-secret risk for v1; secrets must not be committed.

**Status:** accepted

**Considered Options:** cookies/GraphQL · official OAuth 1.0a/API v2 · both
**Consequences:** Auth code resembles twitter-cli more than old xeet; treat cookies as full account access.
