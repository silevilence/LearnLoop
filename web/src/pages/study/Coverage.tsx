import { ProgramCoverage } from './ProgramCoverage'
import { Link } from 'react-router-dom'
import type { Study } from '../../types/study'

const areas: [string, string[], string?][] = [
  ['计算机组成与系统', []],
  ['网络和分布式计算', []],
  ['数据库', ['db'], '建模、查询与分布式存储'],
  ['企业信息化', []],
  ['软件工程方法', []],
  ['管理开发项目', []],
  ['安全保障', []],
  ['规划与可行性分析', []],
  ['需求工程', ['dfd'], '需求获取、验证与管理'],
  ['架构设计', []],
  ['系统设计', ['design'], '面向对象设计和用户界面'],
  ['开发与测试', []],
  ['运维管理', []],
  ['开源技术实践', []],
  ['标准及知识产权', []],
  ['经济与管理', []],
  ['工程数学', ['flow', 'route', 'tree'], '概率统计与其他运筹方法'],
  ['专业英语', []],
]
export function Coverage({ data }: { data: Study }) {
  if (data.scope && data.coverage)
    return (
      <ProgramCoverage data={data} rows={data.coverage} scope={data.scope} />
    )
  return (
    <details className="c-panel">
      <summary>综合知识 · 考点覆盖表</summary>
      <div className="p-study__stack">
        <p>
          按
          <a
            className="p-study__link"
            target="_blank"
            rel="noreferrer"
            href="https://www.tup.tsinghua.edu.cn/booksCenter/book_09190201.html"
          >
            2024 年审定大纲
          </a>
          和
          <a
            className="p-study__link"
            target="_blank"
            rel="noreferrer"
            href="https://www.educity.cn/rk/5356440.html"
          >
            公开范围整理
          </a>
          分组，参考
          <a
            className="p-study__link"
            target="_blank"
            rel="noreferrer"
            href="https://www.tup.tsinghua.edu.cn/booksCenter/book_09190501.html"
          >
            第 2 版教程
          </a>
          。仅统计本任务的已收录小节，未列全所有细目。课程与题目均为原创练习。
        </p>
        {areas.map(([title, ids, gaps], i) => {
          const included = data.lessons.filter((l) => ids.includes(l.id))
          return (
            <div key={title} className="p-study__coverage">
              <strong>
                {i + 1}. {title} · {included.length ? '部分收录' : '未收录'}
              </strong>
              {included.map((l) => {
                const practiced = data.history.some(
                  (a) => a.lesson === l.id && !a.hinted && a.mode === 'first',
                )
                return (
                  <div className="p-study__row" key={l.id}>
                    <div>
                      <Link className="p-study__link" to={'?lesson=' + l.id}>
                        {l.title} →
                      </Link>
                      <small>
                        {l.source} · 第 {l.version} 版
                      </small>
                    </div>
                    <span>
                      {data.progress[l.id]?.read ? '已学' : '待学'} ·{' '}
                      {practiced ? '已练' : '待练'}
                      {data.reviews?.[l.id]?.due ? ' · 待复测' : ''}
                    </span>
                  </div>
                )
              })}
              {included.length > 0 && <p>尚缺 {gaps} 等。</p>}
            </div>
          )
        })}
      </div>
    </details>
  )
}
