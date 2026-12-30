import type { Point } from '../../types/study'
interface Props {
  nodes: Record<string, Point>
  edges: string[]
  weights: number[]
  highlight: string[]
  description: string
  directed?: boolean
}
export function Network({
  nodes,
  edges,
  weights,
  highlight,
  description,
  directed = true,
}: Props) {
  return (
    <svg
      viewBox="0 0 380 162"
      className="p-study__graph"
      role="img"
      aria-label={description}
    >
      {edges.map((edge, i) => {
        const [x, y] = nodes[edge[0]],
          [u, v] = nodes[edge[1]]
        const angle = Math.atan2(v - y, u - x),
          len = Math.hypot(u - x, v - y) - 40
        const active = highlight.includes(edge)
        const sign = (y + v) / 2 > 81 ? 1 : -1
        return (
          <g key={edge} className={active ? 'is-highlighted' : ''}>
            <g
              transform={
                'translate(' +
                x +
                ' ' +
                y +
                ') rotate(' +
                (angle * 180) / Math.PI +
                ')'
              }
            >
              <path d={'M20 0h' + len + (directed ? 'm-7 -5 7 5 -7 5' : '')} />
            </g>
            <g
              transform={
                'translate(' +
                (x + u) / 2 +
                ' ' +
                ((y + v) / 2 + sign * 17) +
                ')'
              }
            >
              <rect x="-13" y="-11" width="26" height="22" rx="6" />
              <text y="5">{weights[i]}</text>
            </g>
          </g>
        )
      })}
      {Object.entries(nodes).map(([name, [x, y]]) => (
        <g key={name}>
          <circle cx={x} cy={y} r="16" />
          <text x={x} y={y + 5}>
            {name}
          </text>
        </g>
      ))}
    </svg>
  )
}
