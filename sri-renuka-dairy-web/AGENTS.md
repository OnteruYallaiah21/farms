<!-- BEGIN:nextjs-agent-rules -->

## This is NOT the Next.js you know

This version has breaking changes — APIs, conventions, and file structure may all differ from your training data. Read the relevant guide in `node_modules/next/dist/docs/` (resolved from this file's directory; in monorepos the `next` package may not be visible from the repo root) before writing any code. Heed deprecation notices.

This block is written and re-added by `next dev` — verify at `node_modules/next/dist/server/lib/generate-agent-files.js`. Removing it from a diff only re-creates the uncommitted change; committing it with your work keeps the tree clean.

<!-- END:nextjs-agent-rules -->

# AGENTS.md

## Project

**Name:** Sri Renuka Dairy Web

**Type:** Next.js web application for the Dairy Farm Management Platform

**API:** `../sri-renuka-dairy-api`

## Stack

- Next.js 16, React, TypeScript strict mode
- Tailwind CSS 4
- TanStack Query
- React Hook Form and Zod

## Rules

- Keep business rules on the API. The web app displays and submits data.
- Call the Go API through the Next.js BFF routes. Do not expose access tokens to the browser.
- Use the API response envelope: `success`, `data`, `error`, `request_id`.
- Implement loading, error, and empty states.
- Frontend role checks are for navigation only. The API remains the authorization authority.
- Do not put seed passwords, tokens, or other secrets in UI copy or documentation.
- Preserve existing unrelated projects unless an intentional migration is requested.

## Local ports

- Web: `http://127.0.0.1:3000`
- API: `http://127.0.0.1:8081`

<!-- BEGIN:nextjs-agent-upgrade -->

## Next.js upgrade reminders

Upgrade reminders emitted by this project's installed Next.js CLI during `next dev` or `next build` are part of the `experimental.agentUpgrade` workflow. Follow these reminders' instructions while respecting user instructions declining upgrades.

<!-- END:nextjs-agent-upgrade -->
