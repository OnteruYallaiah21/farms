# Sri Renuka Dairy Web

Next.js web application for the Sri Renuka Dairy Management Platform.

This project lives in `sri-renuka-dairy-web/` and talks to `sri-renuka-dairy-api`.

## Local setup

`docker compose` **does not work in this folder** — there is no `compose.yaml` here. Use the API folder or repo root (see below).

Start the API first (Docker):

```bash
cd ..   # repo root (DFMS), not sri-renuka-dairy-web
make docker-up
make docker-migrate
```

Or from the API package:

```bash
cd ../sri-renuka-dairy-api
docker compose up -d --build
docker compose exec api /app/migrate up
```

Native API (no Docker):

```bash
cd ../sri-renuka-dairy-api
make run
```

Then start the web app:

```bash
cd ../sri-renuka-dairy-web
cp .env.example .env.local
npm install
npm run dev
```

The web app listens on `http://127.0.0.1:3000`.

The API listens on `http://127.0.0.1:8081`. Interactive API docs are at `http://127.0.0.1:8081/docs`.

Sign in with a local seed account from the API seed process. Passwords are not stored in this repository's documentation.

## Useful commands

```bash
npm run lint
npm run typecheck
npm run build
```
