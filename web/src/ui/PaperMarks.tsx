// PAPER completion checkbox (18x18 rx4, checked filled emphasis1 with path M5 9.3L8 12L13 6.5
// stroke 2 contrasting color, unchecked stroke muted 1.5) and disclosure triangle (M3 5.5H15L9 13.5Z).

const PRIORITY_STROKE: Record<number, string> = {
  1: 'text-p1',
  2: 'text-p2',
  3: 'text-p3',
  4: 'text-paper-muted',
}

export function PaperCheck({
  checked,
  wontDo = false,
  priority = 4,
}: {
  checked: boolean
  wontDo?: boolean
  priority?: 1 | 2 | 3 | 4 | number
}) {
  const strokeTone = PRIORITY_STROKE[priority] ?? 'text-paper-muted'
  return (
    <svg
      viewBox="0 0 18 18"
      aria-hidden="true"
      data-check-mark
      data-paper-check={checked ? 'checked' : 'unchecked'}
      className="h-[18px] w-[18px] shrink-0 transition-transform duration-(--duration-ui) ease-calm"
    >
      {checked ? (
        <>
          <rect x="0.75" y="0.75" width="16.5" height="16.5" rx="4" className="fill-accent" />
          {wontDo ? (
            <line x1="5" y1="9" x2="13" y2="9" stroke="currentColor" strokeWidth="2" strokeLinecap="round" className="text-on-accent" />
          ) : (
            <path
              d="M5 9.3L8 12L13 6.5"
              fill="none"
              stroke="currentColor"
              strokeWidth="2"
              strokeLinecap="round"
              strokeLinejoin="round"
              className="text-on-accent"
            />
          )}
        </>
      ) : (
        <rect
          x="0.75"
          y="0.75"
          width="16.5"
          height="16.5"
          rx="4"
          fill="none"
          stroke="currentColor"
          strokeWidth="1.5"
          className={strokeTone}
        />
      )}
    </svg>
  )
}

export function PaperTriangle({ expanded, className = '' }: { expanded: boolean; className?: string }) {
  return (
    <svg
      viewBox="0 0 18 18"
      aria-hidden="true"
      data-paper-triangle
      className={`h-[14px] w-[14px] shrink-0 text-strong transition-transform duration-(--duration-ui) ease-calm motion-reduce:transition-none ${expanded ? '' : '-rotate-90'}${className ? ` ${className}` : ''}`}
    >
      <path d="M3 5.5H15L9 13.5Z" fill="currentColor" />
    </svg>
  )
}
