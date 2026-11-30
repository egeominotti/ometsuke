import { useAuthIdentity } from '@/api/hooks/useAuthIdentity'
import { Menu, MenuActionItem, MenuChoice, MenuChoiceItem, MenuSeparator } from '@/components/Menu'
import { Tag } from '@/components/Tag'
import { printable } from '@/domain/ids'
import { type ThemeChoice, useTheme } from '../theme/ThemeProvider'

const CHOICES: [ThemeChoice, string][] = [
  ['system', 'Follow the system'],
  ['dark', 'Dark'],
  ['light', 'Light'],
]

const ROLE_TONE = {
  viewer: 'info',
  operator: 'live',
  admin: 'warning',
} as const

/** The Operator button of the top bar (Topbar:43) and the menu it opens: identity/RBAC (when auth is enabled) and theme. */
export function OperatorMenu() {
  const { choice, setChoice } = useTheme()
  const { identity, authenticated } = useAuthIdentity()
  const displayName = authenticated ? printable(identity.name || identity.email || identity.subject || 'Operator') : 'Operator'
  return (
    <Menu
      label="Operator menu"
      trigger={
        <button
          type="button"
          className="box-border h-[28px] cursor-pointer rounded-sm border border-border-strong bg-transparent px-[10px] py-0 text-[13px] leading-5 text-ink [font-family:inherit]"
        >
          {displayName}
        </button>
      }
    >
      {authenticated && (
        <>
          <div className="flex flex-col gap-[4px] px-[12px] py-[6px]">
            <span className="text-label text-ink-muted uppercase">Signed in ({identity.source})</span>
            <span className="truncate font-mono text-code-sm text-ink">
              {printable(identity.email || identity.name || identity.subject)}
            </span>
            <div className="flex flex-wrap gap-[4px]">
              <Tag tone={ROLE_TONE[identity.role]}>{identity.role}</Tag>
              {identity.allowed_clusters?.map((cl) => (
                <Tag key={cl} tone="info">
                  {`cluster:${printable(cl)}`}
                </Tag>
              ))}
            </div>
          </div>
          {identity.source === 'oidc' && (
            <MenuActionItem
              onSelect={() => {
                void fetch('/auth/logout', { method: 'POST', credentials: 'same-origin' }).finally(() => {
                  window.location.assign('/auth/login')
                })
              }}
            >
              Sign out
            </MenuActionItem>
          )}
          <MenuSeparator />
        </>
      )}
      <MenuChoice label="Theme" value={choice} onValueChange={(value) => setChoice(value as ThemeChoice)}>
        {CHOICES.map(([value, label]) => (
          <MenuChoiceItem key={value} value={value}>
            {label}
          </MenuChoiceItem>
        ))}
      </MenuChoice>
    </Menu>
  )
}
