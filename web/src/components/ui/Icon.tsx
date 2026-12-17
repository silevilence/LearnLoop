const paths = {
  dashboard: 'M3 3h7v8H3zM14 3h7v5h-7zM3 15h7v6H3zM14 12h7v9h-7z',
  tasks:
    'M8 5H5a2 2 0 0 0-2 2v13a1 1 0 0 0 1 1h16a1 1 0 0 0 1-1V7a2 2 0 0 0-2-2h-3M8 3h8v4H8zM8 14l3 3 5-6',
  settings:
    'M9 4l1-2h4l1 2 2 1 2.5-.1 2 3.5L20 11v2l1.5 2.6-2 3.5L17 19l-2 1-1 2h-4l-1-2-2-1-2.5.1-2-3.5L4 13v-2L2.5 8.4l2-3.5L7 5z M16 12a4 4 0 1 1-8 0 4 4 0 1 1 8 0',
  calendar: 'M3 5h18v16H3zM7 3v4m10-4v4M3 10h18M7 14h2m3 0h2m-7 3h2',
  table: 'M3 4h18v16H3zM3 9h18M3 14.5h18M9 9v11M15 9v11',
  pen: 'M4 16 17 3l4 4-13 13-5 1zM14 6l4 4M4 16l4 4m5 0h8',
  check: 'M5 12l5 5L20 7',
  clock: 'M21 12a9 9 0 1 1-18 0 9 9 0 1 1 18 0M12 7v5l3 2',
  book: 'M12 6C9 4 6 4 2 4v15c4 0 7 0 10 2 3-2 6-2 10-2V4c-4 0-7 0-10 2v15',
  next: 'm9 6 6 6-6 6',
  back: 'M20 12H4m7-7-7 7 7 7',
  play: 'M6 4v16l13-8z',
  plus: 'M5 12h14M12 5v14',
  trash: 'M3 6h18M9 6V3h6v3M5 6l1 15h12l1-15M10 10v7m4-7v7',
  note: 'M5 3h10l4 4v14H5zM14 3v5h5M9 12h6m-6 4h4',
  repeat:
    'm15 2 4 4-4 4M4 11V9a3 3 0 0 1 3-3h12m-10 8-4 4 4 4m11-11v4a3 3 0 0 1-3 3H5',
  close: 'm6 6 12 12M6 18 18 6',
}
export function Icon({
  name,
  size = 18,
}: {
  name: keyof typeof paths
  size?: number
}) {
  return (
    <svg
      className="c-icon"
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill={name === 'play' ? 'currentColor' : 'none'}
      stroke="currentColor"
      strokeWidth="1.8"
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
    >
      <path d={paths[name]} />
    </svg>
  )
}
