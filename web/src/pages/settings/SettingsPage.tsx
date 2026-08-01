import { FormEvent, useState } from 'react'
import { Button } from '../../components/ui/Button'
import { useToast } from '../../components/ui/useToast'

const DEFAULT_INTERVALS = '1, 2, 4, 7, 15, 30'
export function SettingsPage() {
  const [intervals, setIntervals] = useState(
    () =>
      localStorage.getItem('learnloop.review-intervals') ?? DEFAULT_INTERVALS,
  )
  const { pushToast } = useToast()
  function save(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    localStorage.setItem('learnloop.review-intervals', intervals)
    pushToast('已保存默认复习间隔', 'success')
  }
  return (
    <div className="p-settings">
      <header className="p-page-heading">
        <p className="p-eyebrow">个人工作台</p>
        <h1>设置</h1>
        <p>这些偏好会成为以后新建练习的默认起点。</p>
      </header>
      <section className="p-settings__card">
        <div>
          <p className="p-eyebrow">复习节奏</p>
          <h2>艾宾浩斯默认间隔</h2>
          <p>用英文逗号分隔天数，例如 1, 2, 4, 7。</p>
        </div>
        <form onSubmit={save}>
          <label htmlFor="review-intervals">间隔（天）</label>
          <input
            id="review-intervals"
            onChange={(event) => setIntervals(event.target.value)}
            value={intervals}
          />
          <div className="c-form-actions">
            <Button type="submit" variant="primary">
              保存设置
            </Button>
          </div>
        </form>
      </section>
    </div>
  )
}
