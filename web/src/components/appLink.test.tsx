import { render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, it } from 'vitest'
import { AppLink } from './AppLink'
import { ButtonLink } from './Button'

describe('AppLink', () => {
  it.each(['/\\host', '//x', 'javascript:alert(1)', 'https://evil.example', '/\t/x'])('does not follow %j: it shows the words alone', (href) => {
    const { container } = render(
      <MemoryRouter>
        <AppLink href={href} className="text-caption">
          Next
        </AppLink>
        <ButtonLink variant="outline" href={href}>
          Open
        </ButtonLink>
      </MemoryRouter>,
    )
    expect(container.querySelector('a')).toBeNull()
    expect(screen.getByText('Next')).toHaveClass('text-caption')
    expect(screen.getByText('Open')).toBeInTheDocument()
  })

  it('follows a path of the interface through the router and a place on the page as an anchor, in a router or not', () => {
    render(
      <MemoryRouter>
        <AppLink href="/events?kind=exec">Events</AppLink>
        <AppLink href="#entries">Entries</AppLink>
      </MemoryRouter>,
    )
    expect(screen.getByRole('link', { name: 'Events' })).toHaveAttribute('href', '/events?kind=exec')
    expect(screen.getByRole('link', { name: 'Entries' })).toHaveAttribute('href', '#entries')
  })
})
