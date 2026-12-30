package analyst

import (
	"fmt"
	"strings"
)

// MaterialIssues is intentionally stricter than a raw count. It checks the
// actual item-to-target links, and also catches points without an owner.
func MaterialIssues(s Scope, ts []Topic) map[string]string {
	issues := map[string]string{}
	known := map[string]bool{}
	for _, t := range ts {
		known[t.ID] = true
	}
	seen := map[string]bool{}
	stems := map[string]string{}
	counts := map[string][2]int{}
	for _, t := range ts {
		w := t.Work
		if seen[t.ID] || t.ID == "" {
			issues[t.ID] = "材料编号重复或为空"
		}
		seen[t.ID] = true
		key := StemKey(t.Kind, "", w.Brief)
		if id, ok := stems[key]; ok {
			issues[t.ID] = "材料与 " + id + " 重复"
		}
		stems[key] = t.ID
		pair := counts[t.Area]
		if t.Guided {
			pair[0]++
		} else {
			pair[1]++
		}
		counts[t.Area] = pair
		if w.Kind != t.Kind || w.Target != t.Area || w.Version < 1 || w.Title != t.Title || w.MaterialID != t.ID || w.Guided != t.Guided || w.Source == "" {
			issues[t.ID] = "材料归属、版本或来源不符"
		}
		for _, id := range t.Needs {
			if _, ok := s.Lookup(id); !ok && (!known[id] || t.ID == id) {
				issues[t.ID] = "未知先修项 " + id
			}
		}
		want := 25
		if t.Kind == Essay {
			want = 75
		}
		points := map[string]bool{}
		score := 0
		for i, item := range w.Items {
			if strings.TrimSpace(item.Prompt) == "" || len(item.Points) == 0 {
				issues[t.ID] = fmt.Sprintf("第 %d 问缺题面或评分点", i+1)
			}
			for _, p := range item.Points {
				target, ok := s.Lookup(p.Target)
				if !ok || target.Area != t.Area || p.Name == "" || p.ID == "" || points[p.ID] || p.Score <= 0 || p.Mark != "" || strings.TrimSpace(p.Reference) == "" {
					issues[t.ID] = fmt.Sprintf("第 %d 问评分点 %s 无法独立核对", i+1, p.ID)
				}
				points[p.ID] = true
				score += p.Score
			}
		}
		if score != want {
			issues[t.ID] = fmt.Sprintf("评分合计 %d，目标 %d", score, want)
		}
	}
	for _, a := range s.Areas {
		if a.Subject == Knowledge {
			continue
		}
		pair := counts[a.ID]
		if pair[0] < 1 || pair[1] < 1 {
			issues[a.ID] = "分步题与独立题必须各有一份"
		}
	}
	for _, x := range Inventory(s, nil, ts) {
		if !x.Practice {
			t, ok := s.Lookup(x.ID)
			if ok && !strings.HasPrefix(t.Area, "K") {
				issues[x.ID] = strings.Join(x.Gaps, "、")
			}
		}
	}
	return issues
}
