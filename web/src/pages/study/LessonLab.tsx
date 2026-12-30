import { useState } from 'react'
import { Button } from '../../components/ui/Button'
import type { Lesson } from '../../api/study'
import type { StudyActions } from './useStudy'
import { Diagram, Experiment } from './Experiment'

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
          <Diagram kind={lesson.kind} question={q} />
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
          <Experiment
            kind={lesson.kind}
            question={q}
            saved={saved?.params}
            onSave={save}
            busy={busy}
          />
        </>
      )}
    </>
  )
}
