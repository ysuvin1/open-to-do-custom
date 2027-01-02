// PAPER theme thin 68x68 SVG title icon: viewBox 0 0 60 60, fill none, stroke 1.32,
// round cap/join, geometry within x 10..50 and y 5..55, margin-left -10px.
// Uses only straight lines and circles matched to existing page headings/views.
export type PaperTitleKind =
  | 'today'
  | 'inbox'
  | 'upcoming'
  | 'calendar'
  | 'projects'
  | 'notes'
  | 'habits'
  | 'settings'
  | 'search'
  | 'default'

export function paperTitleKindFor(view?: string, help?: string): PaperTitleKind {
  const key = (view || help || '').toLowerCase()
  if (key.includes('today') || key.includes('day')) return 'today'
  if (key.includes('inbox')) return 'inbox'
  if (key.includes('upcoming')) return 'upcoming'
  if (key.includes('calendar') || key.includes('plan')) return 'calendar'
  if (key.includes('project')) return 'projects'
  if (key.includes('note')) return 'notes'
  if (key.includes('habit')) return 'habits'
  if (key.includes('setting')) return 'settings'
  if (key.includes('search') || key.includes('filter') || key.includes('view')) return 'search'
  return 'default'
}

export function PaperTitleIcon({ kind = 'default', className = '' }: { kind?: PaperTitleKind; className?: string }) {
  return (
    <svg
      viewBox="0 0 60 60"
      fill="none"
      stroke="currentColor"
      strokeWidth="1.32"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      data-paper-title-icon={kind}
      className={`ms-[-10px] mb-1 block h-[68px] w-[68px] shrink-0 text-strong${className ? ` ${className}` : ''}`}
    >
      {kind === 'today' && (
        <>
          <circle cx="30" cy="30" r="10" />
          <line x1="30" y1="9" x2="30" y2="15" />
          <line x1="30" y1="45" x2="30" y2="51" />
          <line x1="11" y1="30" x2="17" y2="30" />
          <line x1="43" y1="30" x2="49" y2="30" />
          <line x1="16.5" y1="16.5" x2="20.5" y2="20.5" />
          <line x1="39.5" y1="39.5" x2="43.5" y2="43.5" />
          <line x1="43.5" y1="16.5" x2="39.5" y2="20.5" />
          <line x1="20.5" y1="39.5" x2="16.5" y2="43.5" />
        </>
      )}
      {kind === 'inbox' && (
        <>
          <polyline points="12,32 12,48 48,48 48,32" />
          <line x1="12" y1="32" x2="22" y2="32" />
          <line x1="38" y1="32" x2="48" y2="32" />
          <polyline points="22,32 25,38 35,38 38,32" />
          <line x1="30" y1="11" x2="30" y2="28" />
          <polyline points="23,22 30,29 37,22" />
        </>
      )}
      {(kind === 'upcoming' || kind === 'calendar') && (
        <>
          <rect x="12" y="14" width="36" height="36" />
          <line x1="12" y1="24" x2="48" y2="24" />
          <line x1="22" y1="9" x2="22" y2="17" />
          <line x1="38" y1="9" x2="38" y2="17" />
          <circle cx="22" cy="33" r="2" data-paper-ornament="" />
          <circle cx="30" cy="33" r="2" data-paper-ornament="" />
          <circle cx="38" cy="33" r="2" data-paper-ornament="" />
          <circle cx="22" cy="42" r="2" data-paper-ornament="" />
          <circle cx="30" cy="42" r="2" data-paper-ornament="" />
        </>
      )}
      {kind === 'projects' && (
        <>
          <polyline points="12,15 26,15 30,20 48,20 48,48 12,48 12,15" />
          <line x1="18" y1="30" x2="42" y2="30" />
          <line x1="18" y1="38" x2="36" y2="38" />
        </>
      )}
      {kind === 'notes' && (
        <>
          <rect x="14" y="9" width="32" height="42" />
          <line x1="20" y1="20" x2="40" y2="20" />
          <line x1="20" y1="29" x2="40" y2="29" />
          <line x1="20" y1="38" x2="33" y2="38" />
        </>
      )}
      {kind === 'habits' && (
        <>
          <circle cx="30" cy="30" r="18" />
          <circle cx="30" cy="30" r="9" data-paper-ornament="" />
          <polyline points="25,30 28.5,33.5 35.5,26" data-paper-ornament="" />
        </>
      )}
      {kind === 'settings' && (
        <>
          <circle cx="30" cy="30" r="7" />
          <circle cx="30" cy="30" r="14" />
          <line x1="30" y1="10" x2="30" y2="16" />
          <line x1="30" y1="44" x2="30" y2="50" />
          <line x1="10" y1="30" x2="16" y2="30" />
          <line x1="44" y1="30" x2="50" y2="30" />
        </>
      )}
      {kind === 'search' && (
        <>
          <circle cx="27" cy="27" r="13" />
          <line x1="36.5" y1="36.5" x2="48" y2="48" />
        </>
      )}
      {kind === 'default' && (
        <>
          <circle cx="17" cy="18" r="4" />
          <line x1="26" y1="18" x2="48" y2="18" />
          <circle cx="17" cy="30" r="4" />
          <line x1="26" y1="30" x2="48" y2="30" />
          <circle cx="17" cy="42" r="4" />
          <line x1="26" y1="42" x2="42" y2="42" />
        </>
      )}
    </svg>
  )
}
