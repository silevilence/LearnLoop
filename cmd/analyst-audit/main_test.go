package main

import (
	"bytes"
	"encoding/json"
	"github.com/stretchr/testify/require"
	"learnloop/internal/analyst"
	"testing"
)

func TestReport(t *testing.T) {
	var out bytes.Buffer
	require.Error(t, report(&out, "K99", true))
	require.NoError(t, report(&out, "C1", false))
	var p analyst.ContentPlan
	require.NoError(t, json.Unmarshal(out.Bytes(), &p))
	require.Len(t, p.Rows, 5)
	require.Len(t, p.Areas, 33)
	out.Reset()
	require.NoError(t, report(&out, "C1", true))
	require.NoError(t, json.Unmarshal(out.Bytes(), &p))
	require.Empty(t, p.Rows)
}

func TestReleaseReportAndCandidate(t *testing.T) {
	var out bytes.Buffer
	require.NoError(t, report(&out, "", true))
	var r analyst.ReleaseAudit
	require.NoError(t, json.Unmarshal(out.Bytes(), &r))
	require.Empty(t, r.Rows)
	require.True(t, r.PublicUsable)
	require.False(t, r.Complete)
	require.Len(t, r.ToVerify, 153)
	out.Reset()
	require.NoError(t, candidate(&out))
	var rows map[string]string
	require.NoError(t, json.Unmarshal(out.Bytes(), &rows))
	require.Len(t, rows, r.Checked)
}
