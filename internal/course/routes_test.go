package course_test

import (
	"testing"

	"learnloop/internal/course"
)

func TestCourseShortestRoutes(t *testing.T) {
	for _, l := range course.Analyst() {
		if l.Kind != "route" {
			continue
		}
		l.Questions = append(l.Questions, course.AdditionalVariants(l.ID)...)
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

func TestCourseKnowledge(t *testing.T) {
	found := 0
	for _, l := range course.Analyst() {
		if err := course.Validate(l); err != nil {
			t.Fatal(l.ID, err)
		}
		if l.ID == "db" || l.ID == "design" {
			if l.Version < 1 || l.Source == "" || len(l.Questions) < 5 {
				t.Fatalf("incomplete %s", l.Title)
			}
			found++
		}
	}
	if found != 2 {
		t.Fatal("missing knowledge groups")
	}
}
