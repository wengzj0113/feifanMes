/** Reads current user's tenant id from persisted auth-storage (zustand persist). */
export function getStoredTenantId(): number | undefined {
  try {
    const raw = localStorage.getItem('auth-storage');
    if (!raw) return undefined;
    const parsed = JSON.parse(raw) as { state?: { user?: { tenantId?: number } } };
    const id = parsed?.state?.user?.tenantId;
    return typeof id === 'number' && id > 0 ? id : undefined;
  } catch {
    return undefined;
  }
}
