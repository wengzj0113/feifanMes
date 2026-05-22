import { describe, it, expect } from 'vitest'
import {
  formatDateTime,
  formatDate,
  getPriorityColor,
  getPriorityLevel,
  isOverdue,
  getPageFromParams,
  getPageSizeFromParams,
} from './helpers'

describe('formatDateTime', () => {
  it('returns dash for null/undefined', () => {
    expect(formatDateTime(null)).toBe('-')
    expect(formatDateTime(undefined)).toBe('-')
    expect(formatDateTime('')).toBe('-')
  })
  it('formats valid date', () => {
    expect(formatDateTime('2024-01-15T10:30:00')).toBe('2024-01-15 10:30')
  })
})

describe('formatDate', () => {
  it('returns dash for null/undefined', () => {
    expect(formatDate(null)).toBe('-')
    expect(formatDate(undefined)).toBe('-')
  })
  it('formats valid date', () => {
    expect(formatDate('2024-01-15T10:30:00')).toBe('2024-01-15')
  })
})

describe('getPriorityColor', () => {
  it('returns red for priority >= 9', () => {
    expect(getPriorityColor(9)).toBe('#EA4335')
    expect(getPriorityColor(10)).toBe('#EA4335')
  })
  it('returns orange for priority 7-8', () => {
    expect(getPriorityColor(7)).toBe('#FF9800')
    expect(getPriorityColor(8)).toBe('#FF9800')
  })
  it('returns blue for priority 4-6', () => {
    expect(getPriorityColor(4)).toBe('#1A73E8')
    expect(getPriorityColor(6)).toBe('#1A73E8')
  })
  it('returns gray for priority 1-3', () => {
    expect(getPriorityColor(1)).toBe('#9E9E9E')
    expect(getPriorityColor(3)).toBe('#9E9E9E')
  })
})

describe('getPriorityLevel', () => {
  it('returns correct levels', () => {
    expect(getPriorityLevel(10)).toBe('最高')
    expect(getPriorityLevel(9)).toBe('最高')
    expect(getPriorityLevel(7)).toBe('紧急')
    expect(getPriorityLevel(4)).toBe('中等')
    expect(getPriorityLevel(1)).toBe('普通')
  })
})

describe('isOverdue', () => {
  it('returns false for null/undefined', () => {
    expect(isOverdue(null)).toBe(false)
    expect(isOverdue(undefined)).toBe(false)
  })
  it('returns true for past date', () => {
    expect(isOverdue('2020-01-01')).toBe(true)
  })
  it('returns false for future date', () => {
    expect(isOverdue('2099-12-31')).toBe(false)
  })
})

describe('getPageFromParams', () => {
  it('returns 1 for missing page', () => {
    expect(getPageFromParams('')).toBe(1)
    expect(getPageFromParams('?a=1')).toBe(1)
  })
  it('parses page from query string', () => {
    expect(getPageFromParams('?page=3')).toBe(3)
    expect(getPageFromParams('?page=abc')).toBe(1)
  })
})

describe('getPageSizeFromParams', () => {
  it('returns 20 for missing pageSize', () => {
    expect(getPageSizeFromParams('')).toBe(20)
  })
  it('parses pageSize from query string', () => {
    expect(getPageSizeFromParams('?pageSize=50')).toBe(50)
  })
})
