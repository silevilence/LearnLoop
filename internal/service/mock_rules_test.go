package service

import (
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"testing"
	"time"
)

func TestMockBatchRulesAndSnapshots(t *testing.T) {
	tr := newTrial(t)
	require.Nil(t, tr.state.Simulation)
	tr.prepare()
	presets := tr.state.Simulation.Batches
	require.Len(t, presets, 2)
	latest := presets[0]
	require.Equal(t, 240, latest.Joint)
	require.Equal(t, 120, latest.Earliest)
	require.Equal(t, 150, latest.Lock)
	require.Equal(t, 180, latest.CaseSubmit)
	require.Equal(t, 120, latest.Essay)
	require.Equal(t, 75, latest.Max)
	require.Equal(t, 45, latest.Line)
	require.Contains(t, latest.TimingSource, "hunan.gov.cn")
	require.Contains(t, latest.ScoreSource, "hunan.gov.cn")
	require.Equal(t, "练习预设", latest.Format.Status)
	require.Equal(t, 75, latest.Format.Questions)
	tr.reject(StudyCommand{Action: "mockRules", Kind: "official", Version: "2099"})
	v := tr.do(StudyCommand{Action: "mockRules", Kind: "short", Version: presets[1].Version})
	require.Equal(t, "short", v.Simulation.Mode)
	v = tr.do(StudyCommand{Action: "startExam", Minutes: 12})
	require.Equal(t, 12, v.Exam.Rules.Joint)
	require.Equal(t, 6, v.Exam.Rules.Format.Questions)
	tr.day = tr.day.Add(12 * time.Minute)
	v = tr.do(StudyCommand{Action: "collect"})
	require.True(t, v.Simulation.ShortSeen)
	v = tr.do(StudyCommand{Action: "mockRules", Kind: "strict", Version: latest.Version})
	require.Equal(t, latest.Version, v.Simulation.Rules.Version)
	require.Equal(t, 12, v.Exams[0].Rules.Joint)
	require.Equal(t, presets[1].Version, v.Exams[0].Rules.Version)
	latest.Format.Questions = 1
	require.Equal(t, 75, analyst.ExamBatches()[0].Format.Questions)
}
