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
	units = append(units, group1()...)
	units = append(units, group2()...)
	units = append(units, group3()...)
	units = append(units, group4()...)
	units = append(units, group5()...)
	units = append(units, group6()...)
	units = append(units, group7()...)
	units = append(units, group8()...)
	units = append(units, group9()...)
	units = append(units, group10()...)
	units = append(units, group11()...)
	units = append(units, group12()...)
	units = append(units, group13()...)
	units = append(units, group14()...)
	units = append(units, group15()...)
	units = append(units, group16()...)
	units = append(units, group17()...)
	units = append(units, group18()...)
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
		q.Material = assessmentContexts[u.ID]
		if j == 1 && u.Material != "" {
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

// A learner can receive a question without opening the lesson, including in daily drills.
var assessmentContexts = map[string]string{
	"k2-1":  "按 1 B = 8 bit，1 Mb/s = 1,000,000 bit/s 计算。未列出的开销忽略。",
	"k2-7":  "订单接口要求必填字段有效、资源存在、更新时业务版本一致。同一操作号与相同内容的成功请求重发时不得重复写入。",
	"k4-2":  "本项目按业务决策、数据日常维护、平台运行和使用分析四类职责分工。",
	"k6-4":  "金额以万元计，PV 表示计划价值，EV 表示挣值，AC 表示实际成本。按同一统计日判断。",
	"k7-2":  "按内部约定只提供任务必需的信息。普通演示不得使用实际业务资料，查阅完整原件须经批准并留痕。",
	"k7-3":  "园区将对外接入、内部业务、数据存储和运维管理分区。按资源的直接职责判断。",
	"k7-5":  "本次演练的 RTO 为 60 分钟，RPO 为 15 分钟，等于上限算达标。",
	"k7-7":  "同一任务期间各部件失效独立，不考虑维修。切换按必定成功计算。",
	"k11-2": "退款按优先次序判断。没有原单先补单，超过 7 天交人工复核，金额大于 500 元须主管批准，其他自动受理。命中一条即停止。",
	"k11-4": "系统采用边界、控制、实体与仓储对象分工的设计。",
	"k13-1": "只统计约定服务时间内的业务不可用时间，重叠中断只计算一次。",
	"k13-3": "本次演练依次核实影响、限制影响并恢复业务、验证服务、事后复盘。",
	"k13-6": "按业务价值与技术状态评估。保留健康系统，必要时封装，无法维护的关键能力另行重建，依赖已解除的无用系统可归档。",
	"k14-2": "示例项目要求重要改动先讨论，再附测试和说明提请合并，按评审意见完善，合并后跟踪发布。",
	"k15-2": "假设甲版适用于仓库终端，7 月 1 日切换为乙版。按签订合同时的版本执行。两版均不适用于门店终端。",
	"k16-2": "同一资源一次只能选择一个用途。金额单位为万元，除特别说明外均为同一期间的净收益。",
	"k17-3": "所有选项按（甲件数，乙件数）表示。只在给出的四个组合中选择，等于资源上限也可行。",
}

// SharedPassage distinguishes a reading passage from the common rules shown
// for independent problems. The full question key still includes both.
func SharedPassage(material string) bool {
	if material == "" {
		return false
	}
	for _, rule := range assessmentContexts {
		if material == rule {
			return false
		}
	}
	return true
}
