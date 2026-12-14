import { afterEach, describe, expect, it, vi } from 'vitest'
import { newlineKeyLabel, sendKeyLabel, shiftNewlineKeyLabel } from './platform'

afterEach(() => vi.unstubAllGlobals())

describe('key labels', () => {
  it('sends with ↵ everywhere', () => {
    expect(sendKeyLabel()).toBe('↵')
  })

  it('shows ⌥↵ for a new line on macOS', () => {
    vi.stubGlobal('navigator', { platform: 'MacIntel', userAgent: 'Macintosh' })
    expect(newlineKeyLabel()).toBe('⌥↵')
    expect(shiftNewlineKeyLabel()).toBe('⇧↵')
  })

  it('shows Alt↵ for a new line on Windows', () => {
    vi.stubGlobal('navigator', { platform: 'Win32', userAgent: 'Windows NT 10.0' })
    expect(newlineKeyLabel()).toBe('Alt↵')
    expect(shiftNewlineKeyLabel()).toBe('Shift↵')
  })

  it('shows Alt↵ for a new line on Linux', () => {
    vi.stubGlobal('navigator', { platform: 'Linux x86_64', userAgent: 'X11; Linux x86_64' })
    expect(newlineKeyLabel()).toBe('Alt↵')
  })
})
