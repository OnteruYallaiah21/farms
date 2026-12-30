# Testing

Run the full suite with:

```bash
make test
make test-race
make test-integration
make test-e2e
```

Unit tests cover handlers, services, validators, middleware, and authorization.

Repository, integration, and end-to-end tests use a disposable PostgreSQL database. Set `TEST_DATABASE_URL` to override the default local database `dairy_management_test` on `127.0.0.1:5433`. Tests skip when PostgreSQL is unavailable.

Never run automated tests against a production database.
