import { fireEvent, render, screen } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { describe, expect, it, vi } from 'vitest'
import { Button, ButtonDownload, ButtonLink } from './Button'
import { PageHeader } from './PageHeader'
import { RefMark } from './RefMark'
import { RichText } from './RichText'
import type { Sentence } from '../domain/sentence'

describe('ButtonLink', () => {
  it('is a link named by its words, with the seal chip hidden from the name', () => {
    render(
      <ButtonLink variant="primary" size={36} seal="approved" href="/audit">
        Approve and isolate
      </ButtonLink>,
    )
    const link = screen.getByRole('link', { name: 'Approve and isolate' })
    expect(link).toHaveAttribute('href', '/audit')
    expect(link).toHaveAttribute('data-variant', 'primary')
    expect(screen.getByText('✓')).toHaveAttribute('aria-hidden', 'true')
  })

  it('goes through the router inside one', () => {
    render(
      <MemoryRouter>
        <ButtonLink variant="outline" href="/events">
          Open the ledger
        </ButtonLink>
      </MemoryRouter>,
    )
    expect(screen.getByRole('link', { name: 'Open the ledger' })).toHaveAttribute('href', '/events')
  })
})

describe('ButtonDownload', () => {
  it('is a plain download link in the look of the button, also inside a router', () => {
    render(
      <MemoryRouter>
        <ButtonDownload variant="outline" strong href="/api/v1/audit/export">
          Export as JSON lines
        </ButtonDownload>
        <Button variant="outline" strong>
          Compare
        </Button>
      </MemoryRouter>,
    )
    const link = screen.getByRole('link', { name: 'Export as JSON lines' })
    expect(link).toHaveAttribute('href', '/api/v1/audit/export')
    expect(link).toHaveAttribute('download')
    const button = screen.getByRole('button', { name: 'Compare' })
    for (const c of button.className.split(' ')) expect(link).toHaveClass(c)
    expect(link).toHaveClass('inline-flex', 'items-center', 'no-underline')
  })

  it('shows a path outside the interface as its words only', () => {
    render(
      <ButtonDownload variant="outline" href="https://evil.example/x">
        Export
      </ButtonDownload>,
    )
    expect(screen.queryByRole('link')).toBeNull()
    expect(screen.getByText('Export').tagName).toBe('SPAN')
  })
})

describe('Button', () => {
  it('is a button that runs its handler', () => {
    const onClick = vi.fn()
    render(
      <Button variant="outline" onClick={onClick}>
        Hold the stream
      </Button>,
    )
    fireEvent.click(screen.getByRole('button', { name: 'Hold the stream' }))
    expect(onClick).toHaveBeenCalledTimes(1)
  })

  it('has type button, so it never submits a form by accident', () => {
    render(<Button variant="primary">Load a policy</Button>)
    expect(screen.getByRole('button')).toHaveAttribute('type', 'button')
  })

  it('names itself by its words when sealed, and shows the icon', () => {
    render(
      <Button variant="outline" size={36} seal="rejected" icon={<svg data-testid="icon" />}>
        Reject
      </Button>,
    )
    expect(screen.getByRole('button', { name: 'Reject' })).toBeInTheDocument()
    expect(screen.getByTestId('icon')).toBeInTheDocument()
  })
})

describe('RichText', () => {
  const sentence: Sentence = [
    'In ',
    { code: '6,180' },
    { tone: 'success', text: 'None were lost.' },
    { link: 'Two are waiting', to: '/decisions' },
    '<b>x</b>',
  ]

  it('renders code, a tone, a link and literal text', () => {
    const { container } = render(
      <MemoryRouter>
        <p>
          <RichText value={sentence} />
        </p>
      </MemoryRouter>,
    )
    expect(container.querySelectorAll('code')).toHaveLength(1)
    expect(container.querySelector('code')).toHaveTextContent('6,180')
    expect(screen.getByRole('link', { name: 'Two are waiting' })).toHaveAttribute('href', '/decisions')
    expect(screen.getByText('None were lost.')).toHaveAttribute('data-tone', 'success')
    expect(container.querySelector('b')).toBeNull()
    expect(container).toHaveTextContent('<b>x</b>')
    expect(container.querySelector('p')?.lastChild?.textContent).toBe('<b>x</b>')
  })

  it('draws nothing for a part that is null or of no known shape, and the rest as it is', () => {
    const broken = ['a', null, { nope: 1 }, { ref: 'x' }, undefined, 'b'] as unknown as Sentence
    const { container } = render(
      <p>
        <RichText value={broken} />
      </p>,
    )
    expect(container.querySelector('p')).toHaveTextContent(/^ab$/)
    expect(container.querySelector('a')).toBeNull()
  })

  it('puts a time that did not parse into its phrase as it came, with no replacement patterns', () => {
    const { container } = render(
      <p>
        <RichText value={[{ at: "$&$'$`", text: 'lost at {at}' }]} />
      </p>,
    )
    expect(container.querySelector('p')).toHaveTextContent(/^lost at \$&\$'\$`$/)
  })

  it('renders without a router, and strong text and references', () => {
    const { container } = render(
      <p>
        <RichText value={[{ strong: 'Nothing' }, ' ', { ref: 2 }, { link: 'a', to: '/x', code: true }]} refTo="#entries" />
      </p>
    )
    expect(container.querySelector('strong')).toHaveTextContent('Nothing')
    expect(screen.getByRole('link', { name: 'Entry 2' })).toHaveAttribute('href', '#entries')
    expect(screen.getByRole('link', { name: 'a' })).toHaveAttribute('href', '/x')
  })

  it('prints the time of a phrase in UTC, as one piece of text in its tone or none', () => {
    const { container } = render(
      <p>
        <RichText
          value={[
            { at: '2026-11-25T13:41:07.250Z', text: '3 events were lost at {at}', tone: 'warning' },
            ' then ',
            { at: '2026-11-25T23:59:00+02:00', text: 'again at {at}‮' },
            { at: 'soon‮', text: ', and at {at}' },
          ]}
        />
      </p>,
    )
    const toned = screen.getByText('3 events were lost at 13:41')
    expect(toned).toHaveAttribute('data-tone', 'warning')
    expect(toned).toHaveClass('text-warning', 'font-semibold')
    expect(toned.childNodes).toHaveLength(1)
    expect(container.querySelector('p')?.textContent).toBe('3 events were lost at 13:41 then again at 21:59⟨U+202E⟩, and at soon⟨U+202E⟩')
  })

  it('names the controls of every part instead of obeying them', () => {
    const { container } = render(<RichText value={['a\u202Eb', { strong: 'c\nd' }, { code: 'e\u200Bf' }]} />)
    expect(container).toHaveTextContent('a⟨U+202E⟩b')
    expect(container.querySelector('strong')?.textContent).toBe('c\\nd')
    expect(container.querySelector('code')).toHaveTextContent('e⟨U+200B⟩f')
  })

  it('follows only links inside the interface; another origin is shown as its words', () => {
    const { container } = render(
      <MemoryRouter>
        <p>
          <RichText
            value={[
              { link: 'evil', to: 'https://evil.example' },
              { link: 'also evil', to: '//evil.example', code: true },
              { link: 'slash', to: '/\\evil.example' },
              { link: 'policy', to: '/policies/x' },
              { link: 'here', to: '#entries' },
            ]}
          />
        </p>
      </MemoryRouter>,
    )
    expect(screen.getAllByRole('link').map((a) => a.getAttribute('href'))).toEqual(['/policies/x', '#entries'])
    expect(container).toHaveTextContent('evil')
    expect(screen.getByText('also evil')).toHaveClass('font-mono')
    expect(screen.getByText('also evil').closest('a')).toBeNull()
    expect(container.querySelector('a[href*="evil"]')).toBeNull()
  })

  it('draws a tone it does not know, or an inherited name, in the quiet grey', () => {
    render(<RichText value={[{ tone: 'toString' as never, text: 'odd' }]} />)
    expect(screen.getByText('odd')).toHaveClass('text-ink-muted')
  })

  it('renders a reference as plain text without a target', () => {
    render(<RichText value={[{ ref: 3 }]} />)
    expect(screen.getByText('3').closest('a')).toBeNull()
  })
})

describe('RefMark', () => {
  it('is a link with a target and plain without one', () => {
    render(
      <>
        <RefMark n={1} to="#entries" />
        <RefMark n={2} />
      </>,
    )
    expect(screen.getByRole('link', { name: 'Entry 1' })).toHaveAttribute('href', '#entries')
    expect(screen.getByRole('link', { name: 'Entry 1' })).toHaveTextContent(/^1$/)
    expect(screen.getByText('2').closest('a')).toBeNull()
  })
})

describe('PageHeader', () => {
  it('names the page with an h1 and shows the crumb above it', () => {
    render(
      <PageHeader title="Case 0142" crumb={{ label: 'Decisions', to: '/decisions' }}>
        <span>extra</span>
      </PageHeader>,
    )
    expect(screen.getByRole('heading', { level: 1, name: 'Case 0142' })).toBeInTheDocument()
    expect(screen.getByRole('link', { name: 'Decisions' })).toHaveAttribute('href', '/decisions')
    expect(screen.getByText('extra')).toBeInTheDocument()
  })

  it('sets a mono title in mono', () => {
    render(<PageHeader title="shadow-write-guard" mono />)
    expect(screen.getByRole('heading', { level: 1 })).toHaveAttribute('data-mono', 'true')
  })
})
