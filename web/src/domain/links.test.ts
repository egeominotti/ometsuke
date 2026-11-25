import { describe, expect, it } from 'vitest'
import { isAppHref } from './links'

describe('isAppHref', () => {
  it('accepts a path of the interface and a place on the page', () => {
    for (const href of ['/events', '/policies/tmp-binary-connect', '/tree/abc?process=a%3D', '#entries']) {
      expect(isAppHref(href), href).toBe(true)
    }
  })

  it('refuses another origin, a scheme, and what the URL parser turns into another host', () => {
    for (const href of [
      'https://evil.example',
      '//evil.example',
      '/\\evil.example',
      '/\t/evil.example',
      '/\n/evil.example',
      ' /events',
      'javascript:alert(1)',
      'events',
      '',
    ]) {
      expect(isAppHref(href), JSON.stringify(href)).toBe(false)
    }
  })
})
