import { FormEvent, useState } from 'react'
import { Button } from '../../components/ui/Button'
import { Icon } from '../../components/ui/Icon'
import { useToast } from '../../components/ui/useToast'
import {
  configuredIntervals,
  DEFAULT_INTERVALS,
  INTERVAL_KEY,
  parseIntervals,
} from '../../components/practice/frequency'
export function SettingsPage() {
  const [text, setText] = useState(() => configuredIntervals().join(', '))
  const [saved, setSaved] = useState(text)
  const { pushToast } = useToast()
  const days = parseIntervals(text)
  function save(event: FormEvent) {
    event.preventDefault()
    if (!days.length) return
    try {
      const normalized = days.join(', ')
      localStorage.setItem(INTERVAL_KEY, normalized)
      setText(normalized)
      setSaved(normalized)
      pushToast('已保存默认复习间隔', 'success')
    } catch {
      pushToast('保存失败，请允许浏览器存储本地数据。', 'error')
    }
  }
  return (
    <div className="p-settings">
      <header className="p-page-heading">
        <h1>设置</h1>
      </header>
      <section className="c-panel">
        <div className="p-section-heading">
          <h2>
            <Icon name="repeat" size={21} />
            间隔复习
          </h2>
        </div>
        <p>
          在这台设备上新建「间隔复习」时，默认使用这组间隔。已有练习不受影响。
        </p>
        <form onSubmit={save}>
          <label htmlFor="review-intervals">间隔（天）</label>
          <input
            id="review-intervals"
            value={text}
            aria-invalid={!days.length}
            aria-describedby="interval-help"
            onChange={(e) => setText(e.target.value)}
          />
          <p
            id="interval-help"
            className={days.length ? '' : 'c-field-error'}
            role={days.length ? undefined : 'alert'}
          >
            输入 1 到 3650 之间的整数，用逗号分隔。
          </p>
          {days.length > 0 && (
            <div className="p-settings__preview">
              <strong>复习顺序</strong>
              <ol>
                {days.map((day, i) => (
                  <li key={i}>{day} 天后</li>
                ))}
              </ol>
              <small>
                每次完成后按顺序安排下次复习，最后一个间隔会重复使用。
              </small>
            </div>
          )}
          <div className="c-form-actions">
            <Button
              type="button"
              variant="ghost"
              onClick={() => setText(DEFAULT_INTERVALS.join(', '))}
            >
              恢复默认
            </Button>
            <Button
              type="submit"
              variant="primary"
              disabled={!days.length || text === saved}
            >
              保存设置
            </Button>
          </div>
        </form>
      </section>
    </div>
  )
}
