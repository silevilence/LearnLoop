import { FlowDiagram, FlowLab, type LabProps } from './FlowLab'
import { WeightedDiagram, WeightedLab } from './WeightedLab'
import type { Question } from '../../api/study'

interface Props {
  kind: string
  question: Question
  focus?: string
}
export function Diagram({ kind, question, focus }: Props) {
  const params = question.params
  if (!params) return null
  const props = { params, highlight: focus?.split(',') }
  if (kind === 'flow') return <FlowDiagram {...props} />
  if (kind === 'route' || kind === 'tree')
    return <WeightedDiagram kind={kind} {...props} />
  return null
}
export function Experiment({
  kind,
  question,
  ...props
}: Props & Omit<LabProps, 'params'>) {
  const params = question.params
  if (!params) return null
  if (kind === 'flow') return <FlowLab params={params} {...props} />
  if (kind === 'route' || kind === 'tree')
    return <WeightedLab params={params} kind={kind} {...props} />
  return null
}
