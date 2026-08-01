package service

import "testing"

func TestQuestionForTableDropsStaleCellIDs(t *testing.T) {
	table := PracticeTable{Cells: [][]TableCell{{{Value: "保留", State: TableCellPractice}}}}
	question, err := questionForTable(table, `["0:0","0:1","1:0","bad-id"]`)
	if err != nil {
		t.Fatalf("questionForTable() error = %v", err)
	}
	if !question.Cells[0][0].Required {
		t.Fatal("valid cell should remain required")
	}
	if ids := questionIDs(question); len(ids) != 1 || ids[0] != "0:0" {
		t.Fatalf("question IDs = %v, want [0:0]", ids)
	}
}

func TestPassesErrorCount(t *testing.T) {
	if !passes("error_count", 1, 4, 5) {
		t.Fatal("one error should pass an error-count threshold of one")
	}
	if passes("error_count", 1, 3, 5) {
		t.Fatal("two errors should fail an error-count threshold of one")
	}
}
