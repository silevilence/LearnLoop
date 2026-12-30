package analyst

import (
	"fmt"
	"strconv"

	"learnloop/internal/course"
)

// Each prompt is authored against a concept, independent of its display order.
type alternative struct {
	Label, Meaning string
	Frame          int
}
type probe struct {
	Prompt  string
	Correct int
	Why     string
}
type unit struct {
	ID, Title, Body, Hint string
	Lab                   course.Lab
	Options               []alternative
	Questions             []probe
	Material              string
	NextBlank             string
}

func Lessons() ([]course.Lesson, error) {
	scope := PublicScope()
	units := []unit{
		cacheUnit(),
		requestUnit(),
		ordersUnit(),
		purchaseUnit(),
		statesUnit(),
		criticalUnit(),
		accessUnit(),
		feasibilityUnit(),
		changeUnit(),
		qualityUnit(),
		strategyUnit(),
		branchUnit(),
		switchingUnit(),
		dependencyUnit(),
		creditsUnit(),
		paybackUnit(),
		expectationUnit(),
		englishUnit(),
		databaseEnglishUnit(),
	}
	lessons := make([]course.Lesson, 0, len(units))
	for _, u := range units {
		lesson, err := u.lesson(scope)
		if err != nil {
			return nil, fmt.Errorf("build lesson %s: %w", u.ID, err)
		}
		lessons = append(lessons, lesson)
	}
	return lessons, nil
}

func (u unit) lesson(scope Scope) (course.Lesson, error) {
	t, ok := scope.Lookup(u.ID)
	if !ok || len(u.Questions) != 8 || len(u.Options) != 4 || u.Body == "" {
		return course.Lesson{}, course.ContentIssue("需要学习目标、暖身、首答、订正与五道变式")
	}
	l := course.Lesson{ID: t.ID, Goal: t.Goal, Title: u.Title, Kind: "scene", Body: u.Body, Version: 1, Lab: &u.Lab,
		Source: "LearnLoop 原创 · 综合 " + t.Ref + " · 教程第 2 版 " + t.Textbook}
	for _, a := range scope.Areas {
		if a.ID == t.Area {
			l.Chapter = a.Name
			break
		}
	}
	ids := []string{"warm", "A", "B", "C", "D", "E", "F", "G"}
	for j, p := range u.Questions {
		if p.Correct < 0 || p.Correct >= len(u.Options) {
			return l, course.ContentIssue("答案越界")
		}
		q := course.Question{ID: ids[j], Prompt: p.Prompt, Source: l.Source, Location: "lab", Explanation: p.Why, Hint: u.Hint, Correction: j == 2}
		if j == 1 {
			q.Material = u.Material
			q.NextBlank = u.NextBlank
		}
		for k := range u.Options {
			index := (k + j*3 + len([]rune(u.Title))) % len(u.Options)
			opt := u.Options[index]
			if opt.Frame <= 0 || opt.Frame > len(u.Lab.Frames) || opt.Meaning == "" {
				return l, course.ContentIssue("缺少选项反馈或回看帧")
			}
			q.Options = append(q.Options, opt.Label)
			lead := "再想一想。"
			if index == p.Correct {
				q.Answer = k
				lead = "判断正确。"
			}
			q.Feedback = append(q.Feedback, lead+opt.Meaning)
			q.Focus = append(q.Focus, "lab:"+strconv.Itoa(opt.Frame))
		}
		if j == 0 {
			l.Warmup = q
		} else {
			l.Questions = append(l.Questions, q)
		}
	}
	return l, course.Validate(l)
}
