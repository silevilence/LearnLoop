package course_test

import (
	"testing"

	"learnloop/internal/course"
)

func TestFlowSamples(t *testing.T) {
	l := course.Analyst()[0]
	if err := course.Validate(l); err != nil {
		t.Fatal(err)
	}
	for _, q := range append([]course.Question{l.Warmup}, l.Questions...) {
		want := map[string]string{"warm": "5", "A": "7", "B": "两者同时", "C": "6", "D": "0", "E": "2"}
		if q.Options[q.Answer] != want[q.ID] {
			t.Errorf("%s wrong key", q.ID)
		}
		for exit := 1; exit <= 12; exit++ {
			p := append([]int(nil), q.Params...)
			p[4] = exit
			best := 0
			for a := 0; a <= p[0] && a <= p[1]; a++ {
				for b := 0; b <= p[2] && b <= p[3]; b++ {
					if a+b <= exit && a+b > best {
						best = a + b
					}
				}
			}
			if course.MaxFlow(p) != best {
				t.Errorf("%v: want %d", p, best)
			}
		}
	}
	if len(l.Questions) != 5 {
		t.Fatal("missing variants")
	}
	l.Questions[0].Feedback[0] = ""
	if course.Validate(l) == nil {
		t.Fatal("missing hint accepted")
	}
}

func TestFlowExtraVariants(t *testing.T) {
	for _, q := range course.AdditionalVariants("flow") {
		p := q.Params
		before := course.MaxFlow(p)
		if q.ID == "F" {
			p[0] = 6
			if course.MaxFlow(p)-before != 3 || q.Options[q.Answer] != "3" {
				t.Fatal(q.ID)
			}
		}
		if q.ID == "G" {
			p[3] = 2
			if course.MaxFlow(p) != 6 || q.Options[q.Answer] != "6" {
				t.Fatal(q.ID)
			}
		}
	}
}
