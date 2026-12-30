import { FlowDiagram, FlowLab, type LabProps } from './FlowLab'
import { WeightedDiagram, WeightedLab } from './WeightedLab'
import type { Question } from '../../api/study'
import { DataFlow } from './DataFlow'

interface Props {
  kind: string
  question: Question
  focus?: string
}
export function Diagram({ kind, question, focus }: Props) {
  if (kind === 'dfd' && question.dfd)
    return <DataFlow context={question.dfd} focus={focus} />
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
  if (kind === 'dfd' && question.dfd)
    return (
      <DataFlow
        context={question.dfd}
        options={question.options}
        focus={props.focus}
        onSave={props.onSave}
        busy={props.busy}
      />
    )
  const params = question.params
  if (!params) return null
  if (kind === 'flow') return <FlowLab params={params} {...props} />
  if (kind === 'route' || kind === 'tree')
    return <WeightedLab params={params} kind={kind} {...props} />
  return null
}
