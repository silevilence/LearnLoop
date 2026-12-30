import { FlowDiagram, FlowLab, type LabProps } from './FlowLab'
import { WeightedDiagram, WeightedLab } from './WeightedLab'
import type { Question } from '../../types/study'
import { DataFlow } from './DataFlow'

interface Props {
  kind: string
  question: Question
  focus?: string
}
type ExperimentProps = Props & Omit<LabProps, 'params'>

function renderExperiment(
  { kind, question, ...props }: ExperimentProps,
  interactive: boolean,
) {
  const params = question.params
  const highlight = props.focus?.split(',')
  switch (kind) {
    case 'dfd':
      return question.dfd ? (
        <DataFlow
          context={question.dfd}
          options={interactive ? question.options : undefined}
          focus={props.focus}
          onSave={props.onSave}
          busy={props.busy}
        />
      ) : null
    case 'flow':
      if (!params) return null
      return interactive ? (
        <FlowLab params={params} {...props} />
      ) : (
        <FlowDiagram params={params} highlight={highlight} />
      )
    case 'route':
    case 'tree':
      if (!params) return null
      return interactive ? (
        <WeightedLab params={params} kind={kind} {...props} />
      ) : (
        <WeightedDiagram kind={kind} params={params} highlight={highlight} />
      )
    default:
      return null
  }
}
export function Diagram(props: Props) {
  return renderExperiment(props, false)
}
export function Experiment(props: ExperimentProps) {
  return renderExperiment(props, true)
}
