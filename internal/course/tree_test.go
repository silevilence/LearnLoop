package course_test

import (
	"strings"
	"testing"

	"learnloop/internal/course"
)

func TestCourseTreeByPrim(t *testing.T) {
	edges := []string{"SA", "AM", "SB", "BM", "MT", "AB"}
	for _, l := range course.Analyst() {
		if l.Kind != "tree" {
			continue
		}
		l.Questions = append(l.Questions, course.AdditionalVariants(l.ID)...)
		if err := course.Validate(l); err != nil {
			t.Fatal(err)
		}
		for _, q := range append([]course.Question{l.Warmup}, l.Questions...) {
			seen := map[byte]bool{'S': true}
			for len(seen) < 5 {
				best := -1
				for i, e := range edges {
					if seen[e[0]] != seen[e[1]] && (best < 0 || q.Params[i] < q.Params[best]) {
						best = i
					}
				}
				if best < 0 || !strings.Contains(q.Options[q.Answer], edges[best]) {
					t.Fatalf("%s: answer does not match Prim", q.ID)
				}
				edge := edges[best]
				seen[edge[0]] = true
				seen[edge[1]] = true
			}
		}
		return
	}
	t.Fatal("missing tree lesson")
}
