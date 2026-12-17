import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { DemoNotice } from './DemoNotice'
import { isPublicDemo, routerBase } from './demo'

describe('routerBase', () => {
  it('leaves the router at the root for the embedded console', () => {
    expect(routerBase('/')).toBeUndefined()
    expect(routerBase('')).toBeUndefined()
  })

  it('mounts the router under the base the demo is built with', () => {
    expect(routerBase('/demo/')).toBe('/demo')
    expect(routerBase('/ometsuke/demo/')).toBe('/ometsuke/demo')
  })
})

describe('isPublicDemo', () => {
  it('is on only when the build sets VITE_PUBLIC_DEMO to 1', () => {
    expect(isPublicDemo({ VITE_PUBLIC_DEMO: '1' })).toBe(true)
    expect(isPublicDemo({ VITE_PUBLIC_DEMO: '0' })).toBe(false)
    expect(isPublicDemo({})).toBe(false)
  })
})

describe('DemoNotice', () => {
  it('says the data is synthetic and links to the installer', () => {
    render(<DemoNotice installHref="https://github.com/egeominotti/ometsuke#install" />)
    expect(screen.getByRole('region', { name: 'Public demo' })).toHaveTextContent(
      'Demo · synthetic data, nothing leaves your browser',
    )
    expect(screen.getByRole('link', { name: 'Install Ometsuke' })).toHaveAttribute(
      'href',
      'https://github.com/egeominotti/ometsuke#install',
    )
  })
})
