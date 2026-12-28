import assert from 'node:assert/strict'
import { spawnSync } from 'node:child_process'
import { test } from 'node:test'
import { fileURLToPath } from 'node:url'

const script = fileURLToPath(new URL('./release-notes.mjs', import.meta.url))
const body =
  '### ✨ 新功能\n\n- 保存笔记\n\n### 🚀 优化\n\n- 打开更快\n\n### 🐛 Bug 修复\n\n- 修复错位'
const log = [
  '# Change Log',
  '## V1.2.30',
  '- 新版本',
  '## V1.2.3',
  body,
  '## v0.0.0',
  '- 首版',
].join('\n\n')

function extract(tag, input = log) {
  return spawnSync(process.execPath, [script, tag], { input, encoding: 'utf8' })
}

test('只提取目标版本，保留分类和段落，兼容 CRLF 与大小写前缀', () => {
  const result = extract('v1.2.3', log.replaceAll('\n', '\r\n'))
  assert.equal(result.status, 0, result.stderr)
  assert.equal(result.stdout.replaceAll('\r\n', '\n'), body + '\n')
  assert.equal(extract('V0.0.0').stdout, '- 首版\n')
  assert.equal(extract('V1.2.30').stdout, '- 新版本\n')
})

test('预发布标识和构建信息必须完全匹配', () => {
  const input = '## V10.2.3-rc.1+build.01\n\n- 候选版'
  assert.equal(extract('v10.2.3-rc.1+build.01', input).stdout, '- 候选版\n')
  assert.equal(extract('V10.2.3', input).status, 1)
})

test('拒绝非语义化标签，即使日志中有同名章节', () => {
  for (const tag of [
    '1.2.3',
    'v1.2',
    'v01.2.3',
    'V1.2.3.4',
    'v1.2.3-01',
    'v1.2.3+',
    'V1.2.3-rc..1',
  ]) {
    const result = extract(tag, '## ' + tag + '\n- 无效')
    assert.match(result.stderr, /无效的语义化版本标签/)
    assert.equal(result.status, 1)
  }
})

test('缺失、重复或无正文时中止发布', () => {
  for (const input of [
    '',
    '## V1.2.30\n- 其他版本',
    log + '\n## v1.2.3\n- 重复',
    '## V1.2.3\n\n## V1.0.0\n- 旧版',
  ]) {
    const result = extract('V1.2.3', input)
    assert.equal(result.status, 1)
    assert.equal(result.stdout, '')
    assert.match(result.stderr, /changelog\.md/)
  }
})
