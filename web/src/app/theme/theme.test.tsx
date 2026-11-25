import { fireEvent, screen, waitFor, act } from '@testing-library/react'
import { createFixtureClient } from '@/fixtures/client'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { mockSystemTheme, renderAt } from '@/test/render'

const theme = () => document.documentElement.dataset.theme

beforeEach(() => {
  localStorage.clear()
  delete document.documentElement.dataset.theme
})
afterEach(() => {
  vi.unstubAllGlobals()
  vi.restoreAllMocks()
})

async function openMenu(): Promise<void> {
  fireEvent.keyDown(screen.getByRole('button', { name: 'Operator' }), { key: 'Enter' })
  await screen.findByRole('menu')
}

describe('the theme', () => {
  it('follows a light system when nothing is stored', async () => {
    mockSystemTheme(true)
    await renderAt('/policies', createFixtureClient())
    expect(theme()).toBe('light')
  })

  it('follows a dark system when nothing is stored', async () => {
    mockSystemTheme(false)
    await renderAt('/policies', createFixtureClient())
    expect(theme()).toBe('dark')
  })

  it('keeps the choice made in the Operator menu', async () => {
    mockSystemTheme(true)
    await renderAt('/policies', createFixtureClient())
    await openMenu()
    fireEvent.click(screen.getByRole('menuitemradio', { name: 'Dark' }))
    expect(localStorage.getItem('ometsuke.theme')).toBe('dark')
    expect(theme()).toBe('dark')
  })

  it('reads the stored choice at the start', async () => {
    mockSystemTheme(false)
    localStorage.setItem('ometsuke.theme', 'light')
    await renderAt('/policies', createFixtureClient())
    expect(theme()).toBe('light')
  })

  it('follows a change of the system while the choice is system', async () => {
    const system = mockSystemTheme(false)
    await renderAt('/policies', createFixtureClient())
    expect(theme()).toBe('dark')
    act(() => system.set(true))
    expect(theme()).toBe('light')
  })

  it('does not follow the system once a choice is made', async () => {
    const system = mockSystemTheme(false)
    localStorage.setItem('ometsuke.theme', 'dark')
    await renderAt('/policies', createFixtureClient())
    act(() => system.set(true))
    expect(theme()).toBe('dark')
  })

  it('still switches when localStorage throws', async () => {
    mockSystemTheme(true)
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('blocked')
    })
    await renderAt('/policies', createFixtureClient())
    expect(theme()).toBe('light')
    await openMenu()
    fireEvent.click(screen.getByRole('menuitemradio', { name: 'Dark' }))
    expect(theme()).toBe('dark')
  })
})

describe('the Operator menu', () => {
  it('offers one group, Theme, and shows the chosen item', async () => {
    mockSystemTheme(true)
    localStorage.setItem('ometsuke.theme', 'dark')
    await renderAt('/policies', createFixtureClient())
    await openMenu()
    expect(screen.getByRole('group', { name: 'Theme' })).toBeInTheDocument()
    const items = screen.getAllByRole('menuitemradio')
    expect(items.map((i) => i.textContent)).toEqual(['Follow the system', 'Dark', 'Light'])
    expect(items.map((i) => i.getAttribute('aria-checked'))).toEqual(['false', 'true', 'false'])
  })

  it('stands in a named region while open, so every part of the page is in a landmark', async () => {
    mockSystemTheme(true)
    await renderAt('/policies', createFixtureClient())
    expect(screen.queryByRole('region', { name: 'Operator menu' })).toBeNull()
    await openMenu()
    expect(screen.getByRole('region', { name: 'Operator menu' })).toContainElement(screen.getByRole('menu'))
    fireEvent.keyDown(screen.getAllByRole('menuitemradio')[0]!, { key: 'Escape' })
    await waitFor(() => expect(screen.queryByRole('region', { name: 'Operator menu' })).toBeNull())
  })

  it('opens with Enter, moves with the arrows, and Escape returns focus to Operator', async () => {
    mockSystemTheme(true)
    await renderAt('/policies', createFixtureClient())
    const operator = screen.getByRole('button', { name: 'Operator' })
    operator.focus()
    await openMenu()
    const items = screen.getAllByRole('menuitemradio')
    await waitFor(() => expect(items[0]).toHaveFocus())
    fireEvent.keyDown(items[0]!, { key: 'ArrowDown' })
    await waitFor(() => expect(items[1]).toHaveFocus())
    fireEvent.keyDown(items[1]!, { key: 'ArrowDown' })
    await waitFor(() => expect(items[2]).toHaveFocus())
    fireEvent.keyDown(items[2]!, { key: 'Escape' })
    await waitFor(() => expect(screen.queryByRole('menu')).not.toBeInTheDocument())
    await waitFor(() => expect(operator).toHaveFocus())
  })

  it('opens without adding a style element, which the console content security policy refuses', async () => {
    mockSystemTheme(true)
    await renderAt('/policies', createFixtureClient())
    const before = document.querySelectorAll('style').length
    await openMenu()
    expect(document.querySelectorAll('style')).toHaveLength(before)
  })
})
