import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import { Button, ButtonLink } from './Button'
import { SEAL_FONT } from './sealFont'
import { SectionSeal } from './SectionSeal'
import { Seal } from './Seal'
import { Tag } from './Tag'

// jsdom has no stylesheet, so these assert the classes that produce the box models and grounds
// the mockups draw. Each case names the mockup line it comes from.
const classes = (el: HTMLElement): string[] => el.className.split(/\s+/)

describe('box models of buttons and links (not unified)', () => {
  it('an outline link is content-box: 32px plus its 1px border is 34px (Main:98)', () => {
    render(<ButtonLink variant="outline" href="/x">Read the case</ButtonLink>)
    const c = classes(screen.getByRole('link'))
    expect(c).toContain('h-[32px]')
    expect(c).toContain('border')
    expect(c).not.toContain('box-border')
  })

  it('an outline button is border-box: 32px in all (Main:28)', () => {
    render(<Button variant="outline">Last 15 minutes</Button>)
    const c = classes(screen.getByRole('button'))
    expect(c).toContain('h-[32px]')
    expect(c).toContain('box-border')
  })

  it('a primary link has no border, so content-box is 32px (Main:75)', () => {
    render(<ButtonLink variant="primary" href="/x">Read the case</ButtonLink>)
    const c = classes(screen.getByRole('link'))
    expect(c).not.toContain('border')
    expect(c).not.toContain('box-border')
  })

  it('a sealed outline link is border-box 36px (DecisionDetail:155)', () => {
    render(<ButtonLink variant="outline" seal="否" href="/x">Reject</ButtonLink>)
    const c = classes(screen.getByRole('link'))
    expect(c).toContain('h-[36px]')
    expect(c).toContain('box-border')
  })

  it('an unsealed 36px outline link is border-box too (ConfirmEnforce:70)', () => {
    render(<ButtonLink variant="outline" size={36} href="/x">Keep watching</ButtonLink>)
    const c = classes(screen.getByRole('link'))
    expect(c).toContain('h-[36px]')
    expect(c).toContain('box-border')
  })

  it('a sealed primary link is content-box 36px without a border (DecisionDetail:154)', () => {
    render(<ButtonLink variant="primary" seal="可" href="/x">Approve and isolate</ButtonLink>)
    const c = classes(screen.getByRole('link'))
    expect(c).toContain('h-[36px]')
    expect(c).not.toContain('box-border')
  })
})

describe('grounds of outline buttons', () => {
  const ground = (el: HTMLElement): 'bg' | 'transparent' | 'other' =>
    classes(el).includes('bg-bg') ? 'bg' : classes(el).includes('bg-transparent') ? 'transparent' : 'other'

  it('unsealed 28 and 32px outline buttons sit on bg (PolicyDetail:42, Main:28, Events:29)', () => {
    render(
      <>
        <Button variant="outline" size={28}>a</Button>
        <Button variant="outline">b</Button>
        <Button variant="outline" icon={<svg />}>c</Button>
      </>,
    )
    for (const name of ['a', 'b', 'c']) expect(ground(screen.getByRole('button', { name }))).toBe('bg')
  })

  it('sealed and 36px outline buttons have no ground of their own (DecisionDetail:155, ConfirmEnforce:70)', () => {
    render(
      <>
        <Button variant="outline" seal="否">Reject</Button>
        <Button variant="outline" size={36}>Keep watching</Button>
      </>,
    )
    expect(ground(screen.getByRole('button', { name: 'Reject' }))).toBe('transparent')
    expect(ground(screen.getByRole('button', { name: 'Keep watching' }))).toBe('transparent')
  })

  it('a strong outline button has 14px sides and semibold, the quiet one 12px and regular (DecisionDetail:131, Main:28)', () => {
    render(
      <>
        <Button variant="outline" strong>Ask</Button>
        <Button variant="outline">Last 15 minutes</Button>
      </>,
    )
    const strong = classes(screen.getByRole('button', { name: 'Ask' }))
    const quiet = classes(screen.getByRole('button', { name: 'Last 15 minutes' }))
    expect(strong).toEqual(expect.arrayContaining(['px-[14px]', 'font-semibold', 'bg-bg', 'h-[32px]']))
    expect(strong).not.toContain('px-[12px]')
    expect(quiet).toContain('px-[12px]')
    expect(quiet).not.toContain('font-semibold')
  })

  it('a sealed outline button is border-box 36px, like its link', () => {
    render(<Button variant="outline" seal="否">Reject</Button>)
    const c = classes(screen.getByRole('button'))
    expect(c).toContain('h-[36px]')
    expect(c).toContain('box-border')
  })
})

describe('the filled tag', () => {
  it('carries the filled ground and the text colour on the element the text sits on', () => {
    render(<Tag tone="danger" filled>Critical</Tag>)
    const tag = screen.getByText('Critical')
    expect(tag.childElementCount).toBe(0)
    expect(classes(tag)).toContain('bg-danger')
    expect(classes(tag)).toContain('border-danger')
    expect(classes(tag)).toContain('text-(color:--figure-on-filled)')
  })

  it('an outline tag has no ground and takes its tone as text', () => {
    render(<Tag tone="warning">Medium</Tag>)
    const c = classes(screen.getByText('Medium'))
    expect(c).toContain('text-warning')
    expect(c.some((n) => n.startsWith('bg-'))).toBe(false)
  })
})

describe('the seal font', () => {
  it('is one constant, used by seals and chips', () => {
    const bare = (f: string): string => f.replaceAll("'", '').replaceAll('"', '')
    expect(SEAL_FONT).toBe("'Noto Sans JP', sans-serif")
    const { container } = render(
      <>
        <SectionSeal char="見" size={32} />
        <Seal verdict="approved" size={30} />
        <Button variant="primary" seal="可">Approve</Button>
      </>,
    )
    for (const el of container.querySelectorAll<HTMLElement>('[lang="ja"]')) {
      expect(bare(el.style.fontFamily)).toBe(bare(SEAL_FONT))
    }
    expect(container.querySelectorAll('[lang="ja"]')).toHaveLength(3)
  })
})
