import { act, fireEvent, render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { CommandWell } from './CommandWell'
import { DefinitionList } from './DefinitionList'
import { Checkbox, Field, InputWell, Select, TextArea, TextInput } from './Field'
import { Notice } from './Notice'

function setClipboard(value: unknown) {
  Object.defineProperty(navigator, 'clipboard', { value, configurable: true })
}

afterEach(() => {
  setClipboard(undefined)
})

describe('Field', () => {
  it('labels its control', () => {
    render(
      <Field label="Kind" htmlFor="kind">
        <Select id="kind">
          <option>Every kind</option>
        </Select>
      </Field>,
    )
    expect(screen.getByLabelText('Kind')).toBe(screen.getByRole('combobox'))
  })

  it('draws every control with native semantics', () => {
    render(
      <>
        <TextInput aria-label="name" mono />
        <TextArea aria-label="reason" rows={3} defaultValue="because" />
        <Checkbox aria-label="redact" defaultChecked />
      </>,
    )
    expect(screen.getByRole('textbox', { name: 'name' })).toHaveAttribute('type', 'text')
    expect(screen.getByRole('textbox', { name: 'reason' })).toHaveValue('because')
    expect(screen.getByRole('checkbox', { name: 'redact' })).toBeChecked()
  })

  it('hides its icon and holds the input that takes the focus', () => {
    render(
      <InputWell icon={<svg data-testid="icon" />}>
        <TextInput bare aria-label="filter" />
      </InputWell>,
    )
    const input = screen.getByRole('textbox', { name: 'filter' })
    input.focus()
    expect(input).toHaveFocus()
    expect(input.parentElement?.matches(':focus-within')).toBe(true)
    expect(screen.getByTestId('icon').parentElement).toHaveAttribute('aria-hidden', 'true')
  })

  it('leaves the ring to the well: a bare control draws no outline of its own', () => {
    render(
      <InputWell icon={<svg />}>
        <Select bare aria-label="container">
          <option>a</option>
        </Select>
      </InputWell>,
    )
    expect(screen.getByRole('combobox', { name: 'container' })).toHaveClass('outline-0')
  })
})

describe('CommandWell', () => {
  it('copies the full text and says so', async () => {
    const writeText = vi.fn().mockResolvedValue(undefined)
    setClipboard({ writeText })
    render(<CommandWell copyText="/tmp/.x/kworkerd --pool 203.0.113.7:4444">/tmp/.x/kworkerd --pool …</CommandWell>)
    await act(() => {
      fireEvent.click(screen.getByRole('button', { name: 'Copy the command line' }))
      return Promise.resolve()
    })
    expect(writeText).toHaveBeenCalledWith('/tmp/.x/kworkerd --pool 203.0.113.7:4444')
    expect(screen.getByRole('status')).toHaveTextContent('Copied')
  })

  it('has no button without a clipboard', () => {
    render(<CommandWell copyText="ls">ls</CommandWell>)
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('has no button without text to copy', () => {
    setClipboard({ writeText: vi.fn() })
    render(<CommandWell>ls</CommandWell>)
    expect(screen.queryByRole('button')).toBeNull()
  })

  it('shows markup as text and creates no element', () => {
    const hostile = '<img src=x onerror=alert(1)>'
    const { container } = render(<CommandWell>{hostile}</CommandWell>)
    expect(screen.getByText(hostile)).toBeInTheDocument()
    expect(container.querySelector('img')).toBeNull()
  })
})

describe('Notice and DefinitionList', () => {
  it('names the warning and carries its text', () => {
    render(<Notice title="How far to trust this entry">The command line can be forged.</Notice>)
    expect(screen.getByText('How far to trust this entry')).toBeInTheDocument()
    expect(screen.getByText('The command line can be forged.')).toBeInTheDocument()
  })

  it('draws the inline notice as a region with its action', () => {
    render(
      <Notice inline title="These policies do not survive a restart." aria-label="Persistence" action={<a href="/settings">How that works</a>}>
        Ometsuke keeps its own copy.
      </Notice>,
    )
    expect(screen.getByRole('region', { name: 'Persistence' })).toHaveTextContent('Ometsuke keeps its own copy.')
    expect(screen.getByRole('link', { name: 'How that works' })).toBeInTheDocument()
  })

  it('lists its rows in the order given, as terms and definitions', () => {
    const { container } = render(
      <DefinitionList
        labelWidth={112}
        rows={[
          { label: 'PID', value: '52714', mono: true },
          { label: 'Exec ID', value: '…NTI3MTQ=', mono: true },
          { label: 'Lineage', value: <>Descends from the container&apos;s first process</> },
        ]}
      />,
    )
    const terms = [...container.querySelectorAll('dt')].map((dt) => dt.textContent)
    expect(terms).toEqual(['PID', 'Exec ID', 'Lineage'])
    expect(container.querySelectorAll('dd')).toHaveLength(3)
    expect(container.querySelector('dl')).toHaveAttribute('data-label-width', '112')
  })
})
