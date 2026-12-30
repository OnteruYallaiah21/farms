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
4. Start tunnel from a **terminal** (not only the editor “Ports → Forward” button):
   ```bash
   cd ..   # DFMS repo root
   make devtunnels
   ```
   The script prints the **live** `https://….devtunnels.ms` URL. Copy that line for your friend.

   **HTTP 403 “Access denied”** usually means:
   - The link is from **Cursor/VS Code port forward** (`kkt8fwvj-3000…`, etc.) and the tunnel is **private**, or
   - `devtunnel connect` is **not running** (host connections = 0).

   Fix: use `make devtunnels` (runs `devtunnel host`, not `connect`). Send the URL printed in that terminal — for tunnel `new-book-cf7h7kf.usw3` that is **https://w7psvmpv-3000.usw3.devtunnels.ms/**.

   Manual host (after port exists on the tunnel):
   ```bash
   devtunnel access create TUNNEL_ID --anonymous
   devtunnel host TUNNEL_ID
   ```

Stop tunnels: `make tunnels-stop`

## Your friend

- Open the link in any browser (phone or laptop).
- **Sign in** (demo accounts after seed):
  - Admin: `support@rdairyfarms.com` / `Welcome@8`
  - Supervisor: `operator@sri-renuka.local` / `Operator123!`

Keep `npm run dev` and the tunnel terminal running while they use the app.