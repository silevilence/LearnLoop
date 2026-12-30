package service

import (
	"cmp"
	"slices"
	"time"

	"github.com/google/uuid"
	"learnloop/internal/analyst"
	"learnloop/internal/model"
)

type PointReview struct {
	Origin   string `json:"origin"`
	Attempt  string `json:"attempt"`
	Draft    string `json:"draft,omitempty"`
	Due      string `json:"due,omitempty"`
	Name     string `json:"name"`
	Point    string `json:"point"`
	Title    string `json:"title"`
	Part     int    `json:"part"`
	Status   string `json:"status"`
	Transfer bool   `json:"transfer,omitempty"`
}
type PointBoard struct {
	Items          []PointReview `json:"items"`
	Due            int           `json:"due"`
	Scheduled      int           `json:"scheduled"`
	Pending        int           `json:"pending"`
	PendingRetries int           `json:"pendingRetries"`
	Checked        int           `json:"checked"`
	Passed         int           `json:"passed"`
}

func schedulePoint(w *model.Writing, c StudyCommand, now time.Time) {
	for _, item := range w.Items {
		for i := range item.Points {
			pt := &item.Points[i]
			if pt.ID != c.Point {
				continue
			}
			if c.Mark == "missed" {
				if pt.Due == "" {
					pt.Due = nextRecall(now, 0)
				}
			} else {
				pt.Due = ""
			}
		}
	}
}

// Follow each original loss through its own revision chain. Other points and
// the original assessment are not overwritten by the most recent submission.
func pointBoard(ws []model.Writing, day string, topics []analyst.Topic) *PointBoard {
	b := &PointBoard{Items: []PointReview{}}
	type key struct{ parent, point string }
	children := map[key]model.Writing{}
	for _, w := range ws {
		if w.Parent == "" {
			continue
		}
		if w.Focus != "" {
			children[key{w.Parent, w.Focus}] = w
			continue
		}
		for _, it := range w.Items {
			for _, pt := range it.Points {
				k := key{w.Parent, pt.ID}
				if _, ok := children[k]; !ok {
					children[k] = w
				}
			}
		}
	}
	inherited := map[key]bool{}
	// Writings are persisted newest first, so inspect the originals first.
	for i := len(ws) - 1; i >= 0; i-- {
		w := ws[i]
		if w.Submitted == "" || w.Focus != "" {
			continue
		}
		for pi, it := range w.Items {
			for _, pt := range it.Points {
				if inherited[key{w.ID, pt.ID}] {
					continue
				}
				row := PointReview{Title: w.Title, Name: pt.Name, Part: pi + 1, Point: pt.ID, Attempt: w.ID, Origin: w.ID}
				if w.Part > 0 {
					row.Part = w.Part
				}
				cur := w
				for depth := 0; pt.Mark == "missed" && depth < len(ws); depth++ {
					row.Due = pt.Due
					if row.Due == "" {
						row.Due = cur.Submitted
					}
					child, ok := children[key{cur.ID, pt.ID}]
					if !ok {
						break
					}
					if child.Submitted == "" {
						row.Draft = child.ID
						break
					}
					cur = child
					row.Attempt = child.ID
					inherited[key{cur.ID, pt.ID}] = true
					for _, part := range child.Items {
						for _, mark := range part.Points {
							if mark.ID == pt.ID {
								pt = mark
							}
						}
					}
				}
				switch pt.Mark {
				case "met":
					b.Checked++
					if row.Attempt == row.Origin {
						continue
					}
					row.Status = "passed"
					row.Due = ""
					b.Passed++
				case "missed":
					b.Checked++
					b.Scheduled++
					if row.Due <= day {
						b.Due++
					}
					row.Status = "missed"
					if row.Draft == "" {
						_, row.Transfer = alternativeMaterial(cur, pt.ID, topics)
					}
				default:
					row.Status = "pending"
					row.Due = ""
					b.Pending++
					if row.Origin != row.Attempt {
						b.PendingRetries++
					}
				}
				b.Items = append(b.Items, row)
			}
		}
	}
	slices.SortStableFunc(b.Items, func(x, y PointReview) int {
		if (x.Due == "") != (y.Due == "") {
			if x.Due == "" {
				return 1
			}
			return -1
		}
		return cmp.Compare(x.Due, y.Due)
	})
	return b
}

func alternativeMaterial(w model.Writing, point string, topics []analyst.Topic) (model.Writing, bool) {
	for _, t := range topics {
		if t.Area != w.Target || t.ID == w.MaterialID {
			continue
		}
		for i, item := range t.Work.Items {
			for _, pt := range item.Points {
				if pt.ID != point {
					continue
				}
				next := t.Work
				next.Kind = w.Kind
				next.Focus = point
				next.Parent = w.ID
				next.Part = i + 1
				next.Items = []model.WrittenItem{{Prompt: item.Prompt + " 本次只练「" + pt.Name + "」。", Points: []model.RubricPoint{pt}}}
				return next, true
			}
		}
	}
	return model.Writing{}, false
}
func startTransfer(d *model.StudyData, w model.Writing, id string) error {
	if !inProgram(d) {
		return ErrInvalidInput
	}
	next, ok := alternativeMaterial(w, id, analyst.Topics())
	if !ok {
		return ErrInvalidInput
	}
	next.ID = uuid.NewString()
	addWriting(d, next)
	return nil
}
