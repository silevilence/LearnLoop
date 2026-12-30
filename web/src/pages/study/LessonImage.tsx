import { useState } from 'react'
import { Button } from '../../components/ui/Button'
import type { Lesson } from '../../types/study'

export function LessonImage({ lesson }: { lesson: Lesson }) {
  const [show, setShow] = useState(false)
  const [error, setError] = useState(false)
  return (
    <figure className="p-study__stack">
      {show ? (
        <img
          referrerPolicy="no-referrer"
          src={lesson.image}
          alt={lesson.alt}
          onError={() => {
            setShow(false)
            setError(true)
          }}
        />
      ) : (
        <div>
          <Button onClick={() => setShow(true)}>
            {error ? '加载失败，重试' : '显示外部插图'}
          </Button>
        </div>
      )}
      <figcaption>{lesson.alt}</figcaption>
    </figure>
  )
}
