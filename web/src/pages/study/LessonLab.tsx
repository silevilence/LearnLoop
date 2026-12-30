import { useState } from 'react'
import { Button } from '../../components/ui/Button'
import type { Lesson } from '../../types/study'
import type { StudyActions } from './useStudy'
import { Diagram, Experiment } from './Experiment'
import { ScenarioLab } from './ScenarioLab'

export function LessonLab({
  lesson,
  data,
  send,
  busy,
}: StudyActions & { lesson: Lesson }) {
  const saved = data.progress[lesson.id]
  const [guess, setGuess] = useState<number>()
  const q = lesson.warmup
  if (!q?.id) return null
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
          {lesson.lab && (
            <ScenarioLab
              lab={lesson.lab}
              saved={saved?.params}
              save={save}
              busy={busy}
            />
          )}
          {lesson.kind === 'text' && !lesson.lab && (
            <div className="p-study__stack">
              <small>对比不同选择</small>
              <div className="p-study__actions">
                {q.options.map((opt, i) => (
                  <Button
                    key={opt}
                    variant={guess === i ? 'primary' : 'secondary'}
                    onClick={() => setGuess(i)}
                  >
                    {opt}
                  </Button>
                ))}
              </div>
              <div>
                <Button loading={busy} onClick={() => save([])}>
                  保存学习位置
                </Button>
              </div>
            </div>
          )}
        </>
      )}
    </>
  )
}
