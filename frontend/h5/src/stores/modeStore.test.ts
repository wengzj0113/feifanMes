import { describe, it, expect, beforeEach } from 'vitest'
import { useModeStore } from './modeStore'

describe('useModeStore', () => {
  beforeEach(() => {
    localStorage.clear()
    useModeStore.setState({ mode: 'simple' })
  })

  it('defaults to simple mode', () => {
    expect(useModeStore.getState().mode).toBe('simple')
  })

  it('toggle switches from simple to detail', () => {
    useModeStore.getState().toggle()
    expect(useModeStore.getState().mode).toBe('detail')
  })

  it('toggle switches from detail to simple', () => {
    useModeStore.setState({ mode: 'detail' })
    useModeStore.getState().toggle()
    expect(useModeStore.getState().mode).toBe('simple')
  })

  it('setMode sets mode directly', () => {
    useModeStore.getState().setMode('detail')
    expect(useModeStore.getState().mode).toBe('detail')
  })

  it('setMode persists to localStorage', () => {
    useModeStore.getState().setMode('detail')
    expect(localStorage.getItem('mes_display_mode')).toBe('detail')
  })
})
