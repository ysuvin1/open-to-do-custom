// @vitest-environment happy-dom
import { describe, expect, it, vi } from 'vitest'
import { click, render } from '../test-utils'
import { PaperTitleIcon } from '../PaperTitleIcon'
import { ListGroupHeader } from './ListGroupHeader'

describe('PAPER dark decoration hooks', () => {
  it('marks only nonsemantic calendar dots and habit details for dark suppression', async () => {
    const { container, unmount } = await render(<><PaperTitleIcon kind="calendar" /><PaperTitleIcon kind="habits" /><PaperTitleIcon kind="inbox" /><PaperTitleIcon kind="default" /></>)
    const calendar = container.querySelector('[data-paper-title-icon="calendar"]')!
    const habits = container.querySelector('[data-paper-title-icon="habits"]')!
    expect(calendar.querySelectorAll('circle[data-paper-ornament]')).toHaveLength(5)
    expect(calendar.querySelector('rect')!.hasAttribute('data-paper-ornament')).toBe(false)
    expect(habits.querySelectorAll('[data-paper-ornament]')).toHaveLength(2)
    expect(habits.querySelector('circle[r="18"]')!.hasAttribute('data-paper-ornament')).toBe(false)
    expect(container.querySelector('[data-paper-title-icon="inbox"] [data-paper-ornament]')).toBeNull()
    expect(container.querySelector('[data-paper-title-icon="default"]')!.getAttribute('aria-hidden')).toBe('true')
    await unmount()
  })

  it('marks only pill counts, preserving the real value and group toggle', async () => {
    const toggle = vi.fn()
    const { container, unmount } = await render(<><ListGroupHeader title="Board" bar={false} count={3} collapsed onToggle={toggle} /><ListGroupHeader title="List" count={0} /></>)
    const [pill, plain] = container.querySelectorAll('[data-group-count]')
    expect(pill.hasAttribute('data-group-count-pill')).toBe(true)
    expect(pill.textContent).toContain('3')
    expect(plain.hasAttribute('data-group-count-pill')).toBe(false)
    expect(plain.textContent).toContain('0')
    const button = container.querySelector('button[data-group-toggle]')!
    expect(button.getAttribute('aria-expanded')).toBe('false')
    await click(button)
    expect(toggle).toHaveBeenCalledOnce()
    await unmount()
  })
})
