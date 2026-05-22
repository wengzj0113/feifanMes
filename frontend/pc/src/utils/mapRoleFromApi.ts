import type { Role } from '@/types';

/** Map API role JSON to camelCase `Role` for the UI. Handles both snake_case and camelCase input. */
export function mapRoleFromApi(raw: Record<string, unknown>): Role {
  return {
    id: Number(raw.id),
    code: String(raw.roleCode ?? raw.role_code ?? raw.code ?? ''),
    name: String(raw.roleName ?? raw.role_name ?? raw.name ?? ''),
    description: raw.description != null ? String(raw.description) : undefined,
    permissions: Array.isArray(raw.permissions) ? (raw.permissions as string[]) : [],
    status: Number(raw.status ?? 0),
    createdAt: String(raw.createdAt ?? raw.created_at ?? ''),
  };
}
