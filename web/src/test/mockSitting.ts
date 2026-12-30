import { sampleStudy } from './studyFixtures'
import type { Sitting, ExamRules } from '../types/simulation'

export const rules: ExamRules = {
  version: 'v1',
  batch: '湖南',
  joint: 240,
  earliest: 120,
  lock: 150,
  caseSubmit: 180,
  essay: 120,
  max: 75,
  line: 45,
  timingSource: 'https://gxt.hunan.gov.cn/',
  policySource: 'https://rsj.beijing.gov.cn/',
  scoreSource: 'https://gxt.hunan.gov.cn/',
  format: {
    status: '练习预设',
    source: 'https://www.educity.cn/',
    questions: 75,
    perChoice: 1,
    order: '综合、案例、论文',
    cases: 5,
    requiredCase: 1,
    choose: 2,
    perCase: 25,
    essays: 4,
    wordsMin: 2000,
    wordsMax: 3000,
  },
}

export function sampleSitting(patch: Partial<Sitting> = {}) {
  const active: Sitting = {
    id: 'mock-a',
    name: '甲卷',
    edition: '1',
    seen: false,
    phase: 'knowledge',
    started: 1000,
    deadline: 9001000,
    earliest: 0,
    knowledgeTimeout: false,
    caseEntered: false,
    caseAbsent: false,
    caseTimeout: false,
    items: [
      { prompt: '首题', options: ['甲选项', '乙选项'] },
      { material: '英文材料', prompt: '第二问', options: ['甲', '乙'] },
    ],
    draft: {
      phase: 'knowledge',
      cursor: 1,
      flags: [false, false],
      choices: [-1, -1],
    },
    ...patch,
  }
  const data = sampleStudy({
    serverNow: 1000,
    lessons: [],
    simulation: {
      rules,
      mode: 'practice',
      batches: [],
      shortSeen: false,
      active,
    },
  })
  return { data, active, busy: false }
}

export function sampleCases() {
  return sampleSitting({
    phase: 'case',
    caseEntered: true,
    items: Array.from({ length: 5 }, (_, i) => ({
      title: '案例' + (i + 1),
      material: '材料' + (i + 1),
      trace: [{ label: '时点', actor: '经理', fact: '交付' }],
      parts: ['说明影响', '如何验证'],
    })),
    draft: {
      phase: 'case',
      cursor: 1,
      flags: Array(5).fill(false),
      picks: [1],
      texts: Array.from({ length: 5 }, () => ['', '']),
    },
  })
}
