import { Menu, MenuChoice, MenuChoiceItem } from '@/components/Menu'
import { type ThemeChoice, useTheme } from '../theme/ThemeProvider'

const CHOICES: [ThemeChoice, string][] = [
  ['system', 'Follow the system'],
  ['dark', 'Dark'],
  ['light', 'Light'],
]

/** The Operator button of the top bar (Topbar:43) and the menu it opens: the theme. */
export function OperatorMenu() {
  const { choice, setChoice } = useTheme()
  return (
    <Menu
      label="Operator menu"
      trigger={
        <button
          type="button"
          className="box-border h-[28px] cursor-pointer rounded-sm border border-border-strong bg-transparent px-[10px] py-0 text-[13px] leading-5 text-ink [font-family:inherit]"
        >
          Operator
        </button>
      }
    >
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
