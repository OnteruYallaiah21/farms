# Report chart rendering (pandas / numpy / matplotlib)

Generates colour bar graphs, line charts, and pies for Home analytics. The Go API calls `render_analytics.py` when generating `GET /api/v1/reports/chart-visuals` and `GET /api/v1/reports/milk-yield-visual`.

## Setup

From the repo root:

```bash
make report-visuals-setup
make report-visuals-smoke
```

This creates `scripts/report_visuals/.venv` (git-ignored). The API auto-uses that interpreter when present.

Optional environment variables (in `sri-renuka-dairy-api/.env`):

- `REPORT_VISUALS_PYTHON_BIN` — explicit python path
- `REPORT_VISUALS_SCRIPT` — path to `render_analytics.py`

## Behaviour

- **Python available:** Home shows PNG charts (correct dual axis for litres vs ₹).
- **Python missing or error:** UI falls back to the built-in React/SVG charts automatically.