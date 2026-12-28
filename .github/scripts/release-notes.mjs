import { readFileSync } from 'node:fs'

const tag = process.argv[2]
const numeric = '(?:0|[1-9][0-9]*)'
// 纯数字的预发布标识不能有前导零，构建信息没有这个限制。
const prerelease = `(?:${numeric}|[0-9]*[A-Za-z-][0-9A-Za-z-]*)`
const semver = new RegExp(
  String.raw`^[vV]${numeric}\.${numeric}\.${numeric}` +
    String.raw`(?:-${prerelease}(?:\.${prerelease})*)?` +
    String.raw`(?:\+[0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*)?$`,
)

function fail(message) {
  console.error(message)
  process.exit(1)
}

if (!semver.test(tag)) fail('无效的语义化版本标签：' + tag)

const version = tag.slice(1)
const matches = readFileSync(0, 'utf8')
  .split(/^##[ \t]+/m)
  .slice(1)
  .filter((section) => {
    const heading = section.split('\n', 1)[0].trim()
    return heading === `V${version}` || heading === `v${version}`
  })
if (matches.length !== 1) {
  fail(
    `changelog.md 中应恰好有一个 ## V${version}，实际有 ${matches.length} 个`,
  )
}

const body = matches[0].split('\n').slice(1).join('\n').trim()
if (!body) fail(`changelog.md 中 V${version} 的正文为空`)
console.log(body)
