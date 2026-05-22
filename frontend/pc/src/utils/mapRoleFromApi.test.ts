import { describe, it, expect } from 'vitest'
import { mapRoleFromApi } from './mapRoleFromApi'

describe('mapRoleFromApi', () => {
  it('maps snake_case API response to Role', () => {
    const raw = {
      id: 1,
      role_code: 'ADMIN',
      role_name: '管理员',
      description: '系统管理员',
      permissions: ['user:read', 'user:write'],
      status: 1,
      created_at: '2024-01-15T10:00:00',
    }
    const result = mapRoleFromApi(raw)
    expect(result).toEqual({
      id: 1,
      code: 'ADMIN',
      name: '管理员',
      description: '系统管理员',
      permissions: ['user:read', 'user:write'],
      status: 1,
      createdAt: '2024-01-15T10:00:00',
    })
  })

  it('handles camelCase fallback', () => {
    const raw = {
      id: 2,
      code: 'USER',
      name: '普通用户',
      status: 1,
      createdAt: '2024-01-15',
    }
    const result = mapRoleFromApi(raw)
    expect(result.code).toBe('USER')
    expect(result.name).toBe('普通用户')
    expect(result.createdAt).toBe('2024-01-15')
  })

  it('handles missing optional fields', () => {
    const raw = { id: 3, role_code: 'TEST', role_name: '测试' }
    const result = mapRoleFromApi(raw)
    expect(result.description).toBeUndefined()
    expect(result.permissions).toEqual([])
    expect(result.status).toBe(0)
    expect(result.createdAt).toBe('')
  })

  it('handles non-array permissions', () => {
    const raw = { id: 4, role_code: 'X', role_name: 'X', permissions: 'invalid' }
    const result = mapRoleFromApi(raw)
    expect(result.permissions).toEqual([])
  })
})
