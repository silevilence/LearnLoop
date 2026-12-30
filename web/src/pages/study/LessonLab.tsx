import { useState } from 'react'
import { Button } from '../../components/ui/Button'
import type { Lesson } from '../../api/study'
import type { StudyActions } from './useStudy'
import { FlowDiagram, FlowLab } from './FlowLab'

export function LessonLab({
  lesson,
  data,
  send,
  busy,
}: StudyActions & { lesson: Lesson }) {
  const saved = data.progress[lesson.id]
  const [guess, setGuess] = useState<number>()
  const q = lesson.warmup
  if (!q) return null
  const revealed = guess !== undefined || saved?.step === 'lab'
  const save = (params: number[]) =>
    void send(
      { action: 'position', step: 'lab', lesson: lesson.id, params },
      '已保存实验位置',
    )
  return (
    <>
      <h3>{q.prompt}</h3>
      {!revealed ? (
        <>
          {lesson.kind === 'flow' && q.params && (
            <FlowDiagram params={q.params} />
          )}
          <small>先猜一猜，不计入成绩或错题。</small>
          <div className="p-study__actions">
            {q.options.map((opt, i) => (
              <Button key={opt} onClick={() => setGuess(i)}>
                {opt}
              </Button>
            ))}
          </div>
        </>
      ) : (
        <>
          <p>
            {guess !== undefined && q.feedback[guess]} {q.explanation}
          </p>
          {lesson.kind === 'flow' && q.params && (
            <FlowLab
              params={q.params}
              saved={saved?.params}
              onSave={save}
              busy={busy}
            />
          )}
        </>
      )}
    </>
  )
}
