# Security

- Passwords are hashed with Argon2id.
- Access tokens are signed with RS256 and validated for issuer, audience, expiry, and algorithm.
- Refresh tokens are stored as SHA-256 hashes and rotated on use.
- Protected routes require a bearer token and an active account.
- Authorization is enforced on the backend.
- Login is rate limited.
- Secrets, tokens, and password hashes are not logged.
- JWT private keys stay in `tmp/jwt` for local development and must be injected as secrets in production.
