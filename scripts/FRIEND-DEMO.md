# Share Sri Renuka DFMS with a friend (Microsoft Dev Tunnels)

## You (host)

1. Install: `brew install --cask devtunnel`
2. Sign in once:
   ```bash
   devtunnel user login -g
   ```
3. Run stack:
   ```bash
   cd sri-renuka-dairy-api && docker compose up -d
   cd ../sri-renuka-dairy-web && npm run dev
   ```
4. Start tunnel (friend does **not** need a Microsoft account; tunnel already allows anonymous):
   ```bash
   cd ..   # DFMS repo root
   make devtunnels
   ```
   Uses `devtunnel connect` (not `host -p` on a saved tunnel — that can error with “batch update of ports”).
5. Send your friend: **https://w7psvmpv-3000.usw3.devtunnels.ms/**

Stop tunnels: `make tunnels-stop`

## Your friend

- Open the link in any browser (phone or laptop).
- **Sign in** (demo accounts after seed):
  - Admin: `support@rdairyfarms.com` / `Welcome@8`
  - Supervisor: `operator@sri-renuka.local` / `Operator123!`

Keep `npm run dev` and the tunnel terminal running while they use the app.