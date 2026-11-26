import { fireEvent, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, it, vi } from 'vitest'
import { createFixtureClient } from '@/fixtures/client'
import { renderAt } from '@/test/render'

it('explains an unrepresentable path at the field before sending a validation request', async () => {
  const client = createFixtureClient()
  const validate = vi.spyOn(client.policies, 'validate')
  await renderAt('/policies/load?guide=1', client)
  const path = screen.getByLabelText('Absolute path')
  fireEvent.change(path, { target: { value: '/srv/a' + String.fromCodePoint(0) + 'b' } })
  expect(path).toHaveAttribute('aria-invalid', 'true')
  expect(path).toHaveAccessibleDescription(/NUL/)
  await userEvent.type(screen.getByLabelText('Policy name'), 'demo')
  await userEvent.click(screen.getByRole('button', { name: 'Review policy' }))
  expect(validate).not.toHaveBeenCalled()
  fireEvent.change(path, { target: { value: '/srv/ordinary' } })
  expect(path).not.toHaveAttribute('aria-invalid', 'true')
  await userEvent.click(screen.getByRole('button', { name: 'Review policy' }))
  expect(validate).toHaveBeenCalledOnce()
})
