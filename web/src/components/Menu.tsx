import { DropdownMenu } from 'radix-ui'
import { type ReactNode, useId } from 'react'

/* No mockup draws a menu; this is its design: a raised surface with a strong hairline and the
   overlay shadow, square corners, items 32px high in the body style, a `live` square before the
   chosen item. It is the one menu of the interface, written on Radix for focus and the keyboard. */

export interface MenuProps {
  /** The element that opens the menu; it must be a button. */
  trigger: ReactNode
  /** The name of the region the open menu stands in, outside every other landmark. */
  label: string
  children: ReactNode
}

export function Menu({ trigger, label, children }: MenuProps) {
  /* Not modal: a modal menu locks the page's scroll by adding a <style> element, which the
     console's content security policy (style-src 'self', no inline styles) refuses. Focus, the
     keyboard and Escape behave the same; a click outside closes the menu and also reaches what
     it lands on, and the page still scrolls under it. */
  return (
    <DropdownMenu.Root modal={false}>
      <DropdownMenu.Trigger asChild>{trigger}</DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        {/* The portal puts the menu at the end of the body, outside the page's landmarks; a named
            region holds it, so all content stays inside one. */}
        <div role="region" aria-label={label}>
          <DropdownMenu.Content
            align="end"
            sideOffset={4}
            className="z-40 min-w-[200px] border border-border-strong bg-surface-raised py-[4px] font-sans text-body text-ink shadow-overlay"
          >
            {children}
          </DropdownMenu.Content>
        </div>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
  )
}

/** A titled group of choices: one value is chosen at a time. */
export function MenuChoice({
  label,
  value,
  onValueChange,
  children,
}: {
  label: string
  value: string
  onValueChange: (value: string) => void
  children: ReactNode
}) {
  const labelId = useId()
  return (
    <DropdownMenu.Group aria-labelledby={labelId}>
      <DropdownMenu.Label id={labelId} className="block px-[12px] pt-[4px] pb-[4px] text-label text-ink-muted uppercase">
        {label}
      </DropdownMenu.Label>
      <DropdownMenu.RadioGroup value={value} onValueChange={onValueChange}>
        {children}
      </DropdownMenu.RadioGroup>
    </DropdownMenu.Group>
  )
}

export function MenuChoiceItem({ value, children }: { value: string; children: ReactNode }) {
  return (
    <DropdownMenu.RadioItem
      value={value}
      className="flex h-[32px] cursor-pointer items-center gap-[8px] px-[12px] text-body outline-none data-[highlighted]:bg-accent-soft"
    >
      <span className="size-[7px] shrink-0">
        <DropdownMenu.ItemIndicator className="block size-[7px] bg-live" />
      </span>
      {children}
    </DropdownMenu.RadioItem>
  )
}

export function MenuSeparator() {
  return <DropdownMenu.Separator className="my-[4px] h-px bg-border" />
}

export function MenuLinkItem({ href, children }: { href: string; children: ReactNode }) {
  return (
    <DropdownMenu.Item asChild>
      <a
        href={href}
        className="flex h-[32px] cursor-pointer items-center gap-[8px] px-[12px] text-body text-ink no-underline outline-none data-[highlighted]:bg-accent-soft"
      >
        {children}
      </a>
    </DropdownMenu.Item>
  )
}

export function MenuActionItem({ onSelect, children }: { onSelect: (event: Event) => void; children: ReactNode }) {
  return (
    <DropdownMenu.Item
      onSelect={onSelect}
      className="flex h-[32px] cursor-pointer items-center gap-[8px] px-[12px] text-body text-ink outline-none data-[highlighted]:bg-accent-soft"
    >
      {children}
    </DropdownMenu.Item>
  )
}
