package service

import (
	"time"

	"github.com/google/uuid"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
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
			if old.Submitted != "" {
				continue
			}
			if c.Kind == analyst.Essay && old.Deadline > 0 || old.Part == 0 && old.MaterialID == c.Lesson && old.Kind == c.Kind && old.Focus == "" {
				return ErrInvalidInput
			}
		}
		w := topic.Work
		if topic.Kind == analyst.Case {
			if c.Kind != analyst.Case {
				return ErrInvalidInput
			}
		} else {
			switch c.Kind {
			case "outline":
				w.Kind = c.Kind
			case "paragraph":
				w = analyst.Manuscript(w, true)
			case analyst.Essay:
				if c.Minutes < 1 || c.Minutes > 240 {
					return ErrInvalidInput
				}
				w = analyst.Manuscript(w, false)
				w.Minutes = c.Minutes
				w.Deadline = now.Add(time.Duration(c.Minutes) * time.Minute).UnixMilli()
			default:
				return ErrInvalidInput
			}
		}
		w.ID = uuid.NewString()
		addWriting(d, w)
		return nil
	}
	return ErrInvalidInput
}
