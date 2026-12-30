import type { Point } from './Network'
export const POINTS: Record<string, Point> = {
  S: [23, 81],
  A: [134, 25],
  B: [134, 137],
  M: [245, 81],
  T: [357, 81],
}
export const edges = ['SA', 'AM', 'SB', 'BM', 'MT', 'AB']
export interface Scheme {
  name: string
  edges: string[]
  total: number
}
export function routes(weights: number[]): Scheme[] {
  return [
    ['SA', 'AM', 'MT'],
    ['SB', 'BM', 'MT'],
    ['SA', 'AB', 'BM', 'MT'],
    ['SB', 'AB', 'AM', 'MT'],
  ]
    .map((route, i) => ({
      name: ['SAMT', 'SBMT', 'SABMT', 'SBAMT'][i].split('').join(' → '),
      edges: route,
      total: route.reduce((sum, e) => sum + weights[edges.indexOf(e)], 0),
    }))
    .sort((a, b) => a.total - b.total)
}
