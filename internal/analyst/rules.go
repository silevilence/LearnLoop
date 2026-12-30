package analyst

import "learnloop/internal/model"

// Timings and national score references were checked against the named batches.
// Wording, point allocations and length targets belong to this practice edition.
func ExamBatches() []model.ExamRules {
	autumn := model.ExamRules{
		Version: "2026-H2.1", Batch: "2026 年下半年 · 湖南第一批",
		Joint: 240, Earliest: 120, Lock: 150, CaseSubmit: 180, Essay: 120, Max: 75, Line: 45,
		TimingSource: "https://gxt.hunan.gov.cn/gxt/rkb/jsjtzgg/202610/t20261016_34082960.html",
		ScoreSource:  "https://gxt.hunan.gov.cn/gxt/rkb/jsjtzgg/202611/t20261126_34112827.html",
		PolicySource: "https://rsj.beijing.gov.cn/ywsite/bjpta/fwzn/cjwt/zyzgks/202603/t20260319_4561593.html",
		Format:       model.PracticeFormat{Status: "练习预设", Source: "https://www.educity.cn/rk/5540837.html", Order: "综合知识 → 案例分析 → 另开论文", Questions: 75, PerChoice: 1, Cases: 5, RequiredCase: 1, Choose: 2, PerCase: 25, Essays: 4, WordsMin: 2000, WordsMax: 3000},
	}
	spring := autumn
	spring.Version = "2026-H1.1"
	spring.Batch = "2026 年上半年 · 湖南考区"
	spring.TimingSource = "https://gxt.hunan.gov.cn/gxt/rkb/jsjtzgg/202605/t20260515_33978082.html"
	return []model.ExamRules{autumn, spring}
}
