/** Paths permitted through the Next.js BFF (`/api/backend/*`). Backend still enforces auth/RBAC. */
export const BACKEND_PROXY_ALLOWED: RegExp[] = [
  /^auth\/me$/,
  /^auth\/change-password$/,
  /^farms$/,
  /^farms\/[0-9a-fA-F-]{36}$/,
  /^users$/,
  /^users\/[0-9a-fA-F-]{36}$/,
  /^roles$/,
  /^permissions$/,
  /^audit-logs$/,
  /^sheds$/,
  /^animals$/,
  /^animals\/[0-9a-fA-F-]{36}$/,
  /^animals\/[0-9a-fA-F-]{36}\/history$/,
  /^animals\/[0-9a-fA-F-]{36}\/purchase$/,
  /^animals\/[0-9a-fA-F-]{36}\/purchase\/attachments$/,
  /^animals\/[0-9a-fA-F-]{36}\/purchase\/attachments\/[0-9a-fA-F-]{36}$/,
  /^animals\/[0-9a-fA-F-]{36}\/status$/,
  /^reports\/overview$/,
  /^reports\/analytics$/,
  /^reports\/milk-yield$/,
  /^reports\/feed-yield$/,
  /^reports\/chart-visuals$/,
  /^reports\/milk-yield-visual$/,
  /^financial-entries$/,
  /^bills$/,
  /^bills\/[0-9a-fA-F-]{36}$/,
  /^bills\/[0-9a-fA-F-]{36}\/decisions$/,
  /^bills\/[0-9a-fA-F-]{36}\/attachments$/,
  /^bills\/[0-9a-fA-F-]{36}\/submit$/,
  /^bills\/[0-9a-fA-F-]{36}\/attachments\/[0-9a-fA-F-]{36}$/,
  /^animal-change-requests$/,
  /^animal-change-requests\/[0-9a-fA-F-]{36}$/,
  /^animal-change-requests\/[0-9a-fA-F-]{36}\/decisions$/,
  /^daily-activities$/,
  /^milk-entries$/,
  /^milk-entries\/starts$/,
  /^feed-entries$/,
  /^milk-customers$/,
  /^milk-sales$/,
  /^milk-sales\/[0-9a-fA-F-]{36}$/,
  /^herd-reports$/,
  /^herd-reports\/[0-9a-fA-F-]{36}\/image$/,
  /^health-holds$/,
  /^health-holds\/[0-9a-fA-F-]{36}\/release$/,
  /^treatments$/,
  /^admin\/data-archive$/,
];

export function isBackendProxyPathAllowed(path: string): boolean {
  return BACKEND_PROXY_ALLOWED.some((pattern) => pattern.test(path));
}

export function isBackendProxyBinaryPath(path: string): boolean {
  return (
    /^herd-reports\/[0-9a-fA-F-]{36}\/image$/.test(path) ||
    /^bills\/[0-9a-fA-F-]{36}\/attachments\/[0-9a-fA-F-]{36}$/.test(path) ||
    /^admin\/data-archive$/.test(path) ||
    /^animals\/[0-9a-fA-F-]{36}\/purchase\/attachments\/[0-9a-fA-F-]{36}$/.test(path)
  );
}