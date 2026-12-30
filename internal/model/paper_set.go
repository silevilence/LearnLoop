package model

import "learnloop/internal/course"

// Only the service can project a paper into a learner-facing view. The original
// set is also serialized with each attempt for stable grading after upgrades.
type PaperSet struct {
	Code, Name, Version    string
	Choices, Cases, Essays []ExamItem
	Materials              map[string]string
}
type ExamItem struct {
	Number, Batch, Minutes, Max                int
	Kind, Target, Level, Family, Share, Origin string
	Rubrics                                    []string
	Choice                                     *course.Question
	Work                                       *Writing
	Example                                    string
}
