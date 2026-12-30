import type { Point } from '../types/study'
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

export function trees(weights: number[]): Scheme[] {
  // The only edge to T is MT. The other three span the four remaining stations.
  return [
    [0, 1, 2, 4],
    [0, 1, 3, 4],
    [0, 2, 3, 4],
    [1, 2, 3, 4],
    [0, 1, 4, 5],
    [0, 3, 4, 5],
    [1, 2, 4, 5],
    [2, 3, 4, 5],
  ]
    .map((ids) => {
      const lines = ids.map((i) => edges[i])
      return {
        name: lines.join('、'),
        edges: lines,
        total: ids.reduce((sum, i) => sum + weights[i], 0),
      }
    })
    .sort((a, b) => a.total - b.total)
}
