package course_test

import (
	"learnloop/internal/course"
	"testing"
)

func TestCourseShortestRoutes(t *testing.T) {
	for _, l := range course.Analyst() {
		if l.Kind != "route" {
			continue
		}
		if err := course.Validate(l); err != nil {
			t.Fatal(err)
		}
		for _, q := range append([]course.Question{l.Warmup}, l.Questions...) {
			p := q.Params
			distances := []int{p[0] + p[1] + p[4], p[2] + p[3] + p[4], p[0] + p[5] + p[3] + p[4], p[2] + p[5] + p[1] + p[4]}
			for i, v := range distances {
				if i != q.Answer && v <= distances[q.Answer] {
					t.Fatalf("%s: no unique shortest route %v", q.ID, distances)
				}
			}
		}
		return
	}
	t.Fatal("missing route lesson")
}
