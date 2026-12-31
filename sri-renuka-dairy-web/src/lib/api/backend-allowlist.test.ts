import { describe, expect, it } from "vitest";

import { isBackendProxyPathAllowed } from "@/lib/api/backend-allowlist";

const sampleUuid = "11111111-1111-1111-1111-111111111111";

/** Paths the UI must reach via `/api/backend/*` (query strings stripped). */
const requiredUiPaths = [
  "auth/me",
  "health-holds",
  `health-holds/${sampleUuid}/release`,
  "treatments",
  "bills",
  `bills/${sampleUuid}`,
  `bills/${sampleUuid}/attachments`,
  `bills/${sampleUuid}/attachments/${sampleUuid}`,
  `bills/${sampleUuid}/decisions`,
  "milk-entries",
  "milk-entries/starts",
  "feed-entries",
  "milk-customers",
  "milk-sales",
  `milk-sales/${sampleUuid}`,
  "herd-reports",
  `herd-reports/${sampleUuid}/image`,
  "animal-change-requests",
  `animal-change-requests/${sampleUuid}/decisions`,
  `animals/${sampleUuid}`,
  `animals/${sampleUuid}/purchase`,
  `animals/${sampleUuid}/status`,
];

describe("backend proxy allowlist", () => {
  it("allows supervisor and admin UI API paths", () => {
    for (const path of requiredUiPaths) {
      expect(isBackendProxyPathAllowed(path), path).toBe(true);
    }
  });

  it("blocks unknown paths (SSRF-style proxy hardening)", () => {
    expect(isBackendProxyPathAllowed("../../../etc/passwd")).toBe(false);
    expect(isBackendProxyPathAllowed("users?page=1")).toBe(false);
    expect(isBackendProxyPathAllowed("internal/debug")).toBe(false);
  });
});