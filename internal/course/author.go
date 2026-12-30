package course

import (
	"fmt"
	"net/url"
	"strings"

	"github.com/google/uuid"
)

type ContentIssue string

func (e ContentIssue) Error() string { return string(e) }

type Draft struct {
	Title     string          `json:"title"`
	Goal      string          `json:"goal"`
	Body      string          `json:"body"`
	Image     string          `json:"image"`
	Alt       string          `json:"alt"`
	Link      string          `json:"link"`
	Template  string          `json:"template"`
	Source    string          `json:"source"`
	Questions []DraftQuestion `json:"questions"`
}

type DraftQuestion struct {
	Prompt      string   `json:"prompt"`
	Options     []string `json:"options"`
	Answer      *int     `json:"answer"`
	Hint        string   `json:"hint"`
	Explanation string   `json:"explanation"`
	Location    string   `json:"location"`
	Source      string   `json:"source"`
}

func webLink(link string) bool {
	u, err := url.Parse(link)
	return err == nil && u.Hostname() != "" && (u.Scheme == "https" || u.Scheme == "http") && u.User == nil
}

func QuestionKey(prompt string) string {
	return strings.ToLower(strings.Join(strings.Fields(prompt), ""))
}

func (q DraftQuestion) Build(l Lesson) (Question, error) {
	if strings.TrimSpace(q.Prompt) == "" || strings.TrimSpace(q.Source) == "" || strings.TrimSpace(q.Hint) == "" || strings.TrimSpace(q.Explanation) == "" {
		return Question{}, ContentIssue("需要题干、来源、提示和解析")
	}
	if len(q.Options) < 2 || len(q.Options) > 8 || q.Answer == nil || *q.Answer < 0 || *q.Answer >= len(q.Options) {
		return Question{}, ContentIssue("需要 2 至 8 个选项及一个有效的答案序号")
	}
	validLocation := q.Location == "body" || q.Location == "lab" && l.Warmup.ID != "" || q.Location == "image" && l.Image != ""
	if !validLocation {
		return Question{}, ContentIssue("回看位置无效，请选择本课的正文、已有实验或插图")
	}
	built := Question{ID: uuid.NewString(), Prompt: strings.TrimSpace(q.Prompt), Source: strings.TrimSpace(q.Source), Location: q.Location, Answer: *q.Answer, Hint: strings.TrimSpace(q.Hint), Explanation: strings.TrimSpace(q.Explanation)}
	seen := map[string]bool{}
	for i, v := range q.Options {
		option := strings.TrimSpace(v)
		if option == "" || seen[option] {
			return Question{}, ContentIssue("选项不能留空或重复")
		}
		seen[option] = true
		built.Options = append(built.Options, option)
		message := "再想想。" + built.Hint
		if i == built.Answer {
			message = "选择正确。"
		}
		built.Feedback = append(built.Feedback, message)
		built.Focus = append(built.Focus, q.Location)
	}
	return built, nil
}

func (d Draft) Build() (Lesson, error) {
	if strings.TrimSpace(d.Title) == "" || strings.TrimSpace(d.Goal) == "" || strings.TrimSpace(d.Body) == "" || strings.TrimSpace(d.Source) == "" {
		return Lesson{}, ContentIssue("请填写标题、学习目标、正文与来源")
	}
	if d.Link != "" && !webLink(d.Link) || d.Image != "" && (!webLink(d.Image) || strings.TrimSpace(d.Alt) == "") {
		return Lesson{}, ContentIssue("链接需要使用 HTTP 或 HTTPS，插图还需填写文字说明")
	}
	l := Lesson{ID: "own-" + uuid.NewString(), Title: strings.TrimSpace(d.Title), Goal: d.Goal, Body: d.Body, Chapter: "自建课程", Source: d.Source, Version: 1, Kind: "text", Image: d.Image, Alt: d.Alt, Link: d.Link}
	if d.Template != "" {
		for _, sample := range Analyst() {
			if sample.Kind == d.Template && sample.Kind != "text" {
				l.Kind = sample.Kind
				l.Warmup = sample.Warmup
				break
			}
		}
		if l.Kind == "text" {
			return Lesson{}, ContentIssue("实验模板无效")
		}
	}
	if len(d.Questions) == 0 || len(d.Questions) > 100 {
		return Lesson{}, ContentIssue("每次发布需要 1 至 100 道题")
	}
	seen := map[string]bool{}
	for i, q := range d.Questions {
		if q.Source == "" {
			q.Source = d.Source
		}
		key := QuestionKey(q.Prompt)
		if seen[key] {
			return Lesson{}, ContentIssue(fmt.Sprintf("第 %d 题与前面的题干重复", i+1))
		}
		seen[key] = true
		item, err := q.Build(l)
		if err != nil {
			return Lesson{}, ContentIssue(fmt.Sprintf("第 %d 题 · %v", i+1, err))
		}
		l.Questions = append(l.Questions, item)
	}
	return l, nil
}
