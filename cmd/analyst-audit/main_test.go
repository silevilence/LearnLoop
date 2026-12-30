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
