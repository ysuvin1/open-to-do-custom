// Today at a glance on a phone (OpenSpec changes phone-modern-look D2, phone-delight
// D10): cards under Today's title, laid out as a bento rather than three equal tiles,
// so nothing is squeezed into a third of the width. Up next, the first open task of
// today whose time has not passed, is the wide card on top: its time large, how soon,
// and its title; it opens the task. Under it Done today, a ring of the tasks completed
// today out of those and the day's open ones, and Late, the tasks from earlier days,
// which scrolls to them. Up next shows only while two open tasks or more are listed (phone-ease D1); either takes the whole row when the other is not shown. The
// open tasks are the ones Today lists, so the cards agree with the list under them,
// also while Done today is hidden.
import { type ReactNode, useMemo } from 'react'
import { useDateTimeFormat } from '../../app/DateTimePrefsProvider'
import { formatMinutes } from '../../lib/duration'
import { completedOn, doneByMe } from '../../lib/dayLists'
import { t } from '../../lib/i18n'
import { useMe } from '../../lib/sharing'
import { useMinuteNow } from '../../lib/timeEntries'
import type { Task } from '../../lib/types'
import { openTaskFromList } from '../transition'

const hhmm = (ms: number) => { const d = new Date(ms); return `${String(d.getHours()).padStart(2, '0')}:${String(d.getMinutes()).padStart(2, '0')}` }

/**
 * The tasks completed today, as the Done today group lists them: a skipped occurrence and
 * a habit's day (counted on the Habits card) not counted (#3891), nor a task someone else
 * completed in a shared list (today-done-by-me).
 */
export function doneToday(all: readonly Task[], today: string, me?: string | null): number {
  const habits = new Set(all.filter((x) => x.habit).map((x) => x.id))
  return completedOn(all, today).filter((x) => !(x.series_id && habits.has(x.series_id)) && doneByMe(x, me)).length
}

/** What the tiles show: from the tasks Today lists, every task (for those completed today) and the earlier count. */
export function glanceOf(listed: readonly Task[], all: readonly Task[], late: number, today: string, now: number, me?: string | null) {
  const done = doneToday(all, today, me)
  const open = listed.filter((x) => !x.completed_at)
  const at = hhmm(now)
  // The next task at a time still ahead; when none is, the first of the day's in the list's order.
  const timed = open
    .filter((x) => x.due?.date === today && x.due.time && x.due.time >= at)
    .sort((a, b) => (a.due!.time! < b.due!.time! ? -1 : a.due!.time! > b.due!.time! ? 1 : 0))[0]
  const next = timed ?? open.find((x) => x.due?.date === today && !x.due.time) ?? null
  // The earlier tasks are in the list too; the ring counts the day's own.
  const total = done + open.filter((x) => x.due?.date === today || !x.due).length
  return { done, total, next, late, open: open.length }
}

/** The day's progress as a flat monochrome ring (no gradients). */
export function Ring({ value, total, small = false }: { value: number; total: number; small?: boolean }) {
  const r = 15, c = 2 * Math.PI * r
  const share = total ? Math.min(1, value / total) : 0
  return (
    <svg viewBox="0 0 36 36" className={`${small ? 'h-5 w-5' : 'h-10 w-10'} shrink-0 -rotate-90`} aria-hidden>
      <circle cx="18" cy="18" r={r} fill="none" strokeWidth={small ? 3.5 : 3} stroke="currentColor" className="text-border-default" />
      <circle cx="18" cy="18" r={r} fill="none" strokeWidth={small ? 3.5 : 3} strokeLinecap="round" stroke="currentColor"
        className={`text-accent ${share > 0 ? '' : 'opacity-0'}`} strokeDasharray={`${share * c} ${c}`} data-glance-ring />
    </svg>
  )
}

/** Minutes from `now` to `hhmm` today, or null once it has passed. */
export function minutesUntil(hhmm: string, now: number): number | null {
  const [h, m] = hhmm.split(':').map(Number)
  const d = new Date(now)
  const mins = h * 60 + m - (d.getHours() * 60 + d.getMinutes())
  return mins >= 0 ? mins : null
}

const CARD = 'paper-core relative flex min-w-0 text-start'
const LABEL = 'text-meta leading-tight text-muted'
/** A card's name, above its figure. */
const KICKER = 'text-meta font-bold text-muted'

/** The Done today card: a button that opens the group once a task was done, a plain card before. */
function DoneCard({ onClick, className, children }: { onClick?: () => void; className: string; children: ReactNode }) {
  return onClick
    ? <button type="button" data-glance="done" onClick={onClick} className={`${className} press-selected`}>{children}</button>
    : <div data-glance="done" className={className}>{children}</div>
}

export function TodayGlance({ listed, all, late, today, onLate, onDone, at }: {
  listed: readonly Task[]; all: readonly Task[]; late: number; today: string; onLate: () => void
  /** Opens the Done today group (phone-calm D6); the card is a button while something was done. */
  onDone?: () => void
  /** A fixed time instead of the clock (a story). */
  at?: number
}) {
  const clock = useMinuteNow(at === undefined)
  // The time in the person's 12- or 24-hour format, as every other list shows it (GitHub issue #2425).
  const { formatTime } = useDateTimeFormat()
  const now = at ?? clock
  const me = useMe()
  const g = useMemo(() => glanceOf(listed, all, late, today, now, me), [listed, all, late, today, now, me])
  if (!g.total && !g.late) return null
  const time = g.next?.due?.time
  const soon = time ? minutesUntil(time, now) : null
  const left = Math.max(0, g.total - g.done)
  return (
    <div data-today-glance className="mb-5 flex flex-col gap-2">
      {/* PAPER: one understated tinted core block (radius 6, padding 13px 14px, no border, no gradients/shadows). */}
      {g.next && g.open > 1 && (
        <button type="button" data-glance="next" onClick={() => openTaskFromList(g.next!.id)}
          className={`${CARD} press-selected flex-col items-start gap-1`}>
          <span className="flex w-full items-baseline justify-between gap-2">
            <span className={KICKER}>{t('Up next')}</span>
            {soon !== null && soon > 0 && <span className={LABEL}>{t('in {time}', { time: formatMinutes(soon) })}</span>}
          </span>
          {time && <span className="text-core tabular-nums text-strong" data-glance-time>{formatTime(time)}</span>}
          <span className="line-clamp-2 min-w-0 text-body font-bold text-strong">{g.next.title}</span>
        </button>
      )}
      <div className="flex flex-wrap items-center gap-4 border-b border-soft pb-3 pt-1">
        <DoneCard onClick={g.done > 0 ? onDone : undefined} className="press-selected flex items-center gap-2.5 text-start">
          <Ring value={g.done} total={g.total} small />
          <span className="text-meta text-muted">{t('Done today')}</span>
          <span className="text-body font-bold tabular-nums text-strong">{g.done}<span className="font-normal text-muted">/{g.total}</span></span>
          {!g.late && left > 0 && <span className="text-meta text-muted tabular-nums">{t('{n} left', { n: left })}</span>}
        </DoneCard>
        {g.late > 0 && (
          <button type="button" data-glance="late" onClick={onLate}
            className="press-selected ms-auto inline-flex items-center gap-1.5 text-meta font-bold text-danger">
            <span>{t('Late')}</span>
            <span className="tabular-nums">{g.late}</span>
          </button>
        )}
      </div>
    </div>
  )
}
