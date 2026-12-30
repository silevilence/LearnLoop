package service

import (
	"github.com/google/uuid"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
	"time"
)

func startTopic(d *model.StudyData, c StudyCommand, now time.Time) error {
	if !inProgram(d) {
		return ErrInvalidInput
	}
	for _, topic := range analyst.Topics() {
		if topic.ID != c.Lesson {
			continue
		}
		for _, old := range d.Writings {
			if old.MaterialID == c.Lesson && old.Kind == c.Kind && old.Submitted == "" && old.Focus == "" {
				return ErrInvalidInput
			}
		}
		w := topic.Work
		if topic.Kind != analyst.Case || c.Kind != analyst.Case {
			return ErrInvalidInput
		}
		w.ID = uuid.NewString()
		addWriting(d, w)
		return nil
	}
	return ErrInvalidInput
}
