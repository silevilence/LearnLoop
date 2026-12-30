package analyst

import (
	"fmt"
	"strings"

	"learnloop/internal/course"
	"learnloop/internal/model"
)

type selection struct{ text, reason string }

func mc(prompt string, answer int, options [4]selection) course.Question {
	q := course.Question{Prompt: prompt, Answer: answer, Explanation: options[answer].reason}
	for _, opt := range options {
		q.Options = append(q.Options, opt.text)
		q.Feedback = append(q.Feedback, opt.reason)
	}
	return q
}

func loadChoices(p *model.PaperSet) {
	var batches [][]course.Question
	if p.Code == "A" {
		p.Materials["A-project"] = "展馆运送展品的单向通道如下。每条边依次标注每分钟容量和单件运费。S→U（8，4），S→V（6，2），U→V（3，1），U→T（4，5），V→T（7，8）。铺设通信线时可沿任一通道双向布线，各边布线成本恰好等于列出的单件运费。"
		p.Materials["A-reading"] = "A mobile client uses (1) to translate an API host name into an IP address. At the server, reserving a seat and creating the booking belong to one database (2). If either change fails, the server must (3) both changes. A developer tests the price function in isolation with a (4) test. After a tax change, the team reruns previous tests to detect (5) in existing behavior."
		batches = [][]course.Question{choicesA01(), choicesA02(), choicesA03(), choicesA04(), choicesA05(), choicesA06(), choicesA07(), choicesA08()}
	} else {
		p.Materials["B-project"] = "展务平台改造。需求梳理 3 天，随后并行进行接口开发 5 天和数据清洗 4 天，二者均完成后联调 2 天。第 6 天末，计划工作预算 48 万元，实际完成工作的预算 42 万元，实际支出 45 万元。另有一个互不关联的报表自动化投资方案，期初投入 90 万元，前三年年末分别净流入 25、35、30 万元。"
		p.Materials["B-reading"] = "A sensor sends occasional status updates using (1), a connectionless transport protocol that does not guarantee delivery. For a file transfer, the gateway instead chooses (2) for a reliable, ordered byte stream. The server uses a database (3) on the device ID to speed up lookups. A reviewer inspects the code without running it, a form of (4) testing. The team then runs the gateway with a real storage adapter to check their interaction during (5) testing."
		batches = [][]course.Question{choicesB01(), choicesB02(), choicesB03(), choicesB04(), choicesB05(), choicesB06(), choicesB07(), choicesB08()}
	}
	for batch, qs := range batches {
		for j := range qs {
			slot := batch*10 + j
			if j >= 10 || slot >= len(p.Choices) {
				continue
			}
			it := &p.Choices[slot]
			q := &qs[j]
			q.ID = fmt.Sprintf("%s-K%02d", p.Code, it.Number)
			q.Family = it.Family
			q.Material = p.Materials[it.Share]
			q.Source = fmt.Sprintf("LearnLoop 原创 · %s · 综合第 %d 题 · %s", p.Name, it.Number, p.Version)
			it.Choice = q
		}
	}
}

func CheckChoices(p model.PaperSet) []string {
	var issues []string
	for _, it := range p.Choices {
		loc := fmt.Sprintf("%s/综合%d", p.Code, it.Number)
		q := it.Choice
		if q == nil {
			issues = append(issues, loc+" 缺题")
			continue
		}
		if it.Share != "" && (strings.TrimSpace(p.Materials[it.Share]) == "" || p.Materials[it.Share] != q.Material) {
			issues = append(issues, loc+" 共用材料缺失或不一致")
		}
		if q.ID == "" || q.Family != it.Family || q.Source == "" || q.Explanation == "" || strings.TrimSpace(q.Prompt) == "" || len(q.Options) != 4 || len(q.Feedback) != 4 || q.Answer < 0 || q.Answer >= 4 {
			issues = append(issues, loc+" 缺选项、答案、解析或来源")
			continue
		}
		seen := map[string]bool{}
		for i, opt := range q.Options {
			k := strings.TrimSpace(opt)
			if k == "" || seen[k] || strings.TrimSpace(q.Feedback[i]) == "" {
				issues = append(issues, fmt.Sprintf("%s 选项%d缺说明或重复", loc, i+1))
			}
			seen[k] = true
		}
		if it.Number >= 71 && (!strings.Contains(q.Material, fmt.Sprintf("(%d)", it.Number-70)) || !strings.Contains(q.Prompt, fmt.Sprintf("(%d)", it.Number-70))) {
			issues = append(issues, loc+" 英语题空号不一致")
		}
	}
	return issues
}
