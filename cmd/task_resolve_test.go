package cmd

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"google.golang.org/api/tasks/v1"
)

func TestResolveTaskTarget_ByID(t *testing.T) {
	want := &tasks.Task{Id: "task-abc-123", Title: "Ship feature"}

	var gotListID, gotTaskID string
	listCalled := false
	pickCalled := false

	got, err := resolveTaskTarget(true, "  task-abc-123  ", nil, "list-1", "Work", taskResolverDeps{
		getByID: func(tasklistID, taskID string) (*tasks.Task, error) {
			gotListID = tasklistID
			gotTaskID = taskID
			return want, nil
		},
		list: func(tasklistID string) ([]*tasks.Task, error) {
			listCalled = true
			return nil, nil
		},
		pick: func(items []*tasks.Task, listTitle string) (int, error) {
			pickCalled = true
			return 0, nil
		},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got != want {
		t.Fatalf("got task %v, want %v", got, want)
	}
	if gotListID != "list-1" || gotTaskID != "task-abc-123" {
		t.Fatalf("getByID called with (%q, %q), want (%q, %q)", gotListID, gotTaskID, "list-1", "task-abc-123")
	}
	if listCalled {
		t.Fatal("expected list not to be called when --id is provided")
	}
	if pickCalled {
		t.Fatal("expected pick not to be called when --id is provided")
	}
}

func TestResolveTaskTarget_IDValidationErrors(t *testing.T) {
	sentinel := errors.New("404 not found")

	tests := []struct {
		name      string
		idFlagSet bool
		taskID    string
		args      []string
		getByID   func(string, string) (*tasks.Task, error)
		wantErr   error
	}{
		{
			name:      "id and positional arg are mutually exclusive",
			idFlagSet: true,
			taskID:    "task-1",
			args:      []string{"1"},
			wantErr:   errConflictingTaskTarget,
		},
		{
			name:      "empty id rejected",
			idFlagSet: true,
			taskID:    "",
			wantErr:   errEmptyTaskID,
		},
		{
			name:      "whitespace-only id rejected",
			idFlagSet: true,
			taskID:    "   ",
			wantErr:   errEmptyTaskID,
		},
		{
			name:      "api lookup error wrapped",
			idFlagSet: true,
			taskID:    "missing-id",
			getByID: func(string, string) (*tasks.Task, error) {
				return nil, sentinel
			},
			wantErr: sentinel,
		},
		{
			name:      "soft-deleted task rejected",
			idFlagSet: true,
			taskID:    "deleted-id",
			getByID: func(string, string) (*tasks.Task, error) {
				return &tasks.Task{Id: "deleted-id", Deleted: true}, nil
			},
			wantErr: errTaskDeleted,
		},
		{
			name:      "too many positional arguments",
			idFlagSet: false,
			args:      []string{"1", "2"},
			wantErr:   errTooManyTaskArgs,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			calledGet := false
			deps := taskResolverDeps{
				getByID: func(listID, taskID string) (*tasks.Task, error) {
					calledGet = true
					if tc.getByID != nil {
						return tc.getByID(listID, taskID)
					}
					return nil, nil
				},
				list: func(string) ([]*tasks.Task, error) {
					t.Fatal("list should not be called")
					return nil, nil
				},
				pick: func([]*tasks.Task, string) (int, error) {
					t.Fatal("pick should not be called")
					return 0, nil
				},
			}

			_, err := resolveTaskTarget(tc.idFlagSet, tc.taskID, tc.args, "list-1", "Work", deps)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("got error %v, want errors.Is(_, %v)", err, tc.wantErr)
			}
			if tc.getByID == nil && calledGet {
				t.Fatal("expected validation failure before API call")
			}
		})
	}
}

func TestResolveTaskTarget_PositionalAndInteractive(t *testing.T) {
	items := []*tasks.Task{
		{Id: "id-1", Title: "First"},
		{Id: "id-2", Title: "Second"},
	}

	t.Run("valid 1-based positional index", func(t *testing.T) {
		got, err := resolveTaskTarget(false, "", []string{"2"}, "list-1", "Work", taskResolverDeps{
			getByID: func(string, string) (*tasks.Task, error) {
				t.Fatal("getByID should not be called")
				return nil, nil
			},
			list: func(string) ([]*tasks.Task, error) {
				return items, nil
			},
			pick: func([]*tasks.Task, string) (int, error) {
				t.Fatal("pick should not be called")
				return 0, nil
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Id != "id-2" {
			t.Fatalf("got task %q, want %q", got.Id, "id-2")
		}
	})

	for _, bad := range []string{"0", "-1", "3", "abc"} {
		t.Run("invalid positional index "+bad, func(t *testing.T) {
			_, err := resolveTaskTarget(false, "", []string{bad}, "list-1", "Work", taskResolverDeps{
				list: func(string) ([]*tasks.Task, error) { return items, nil },
			})
			if !errors.Is(err, errInvalidTaskNumber) {
				t.Fatalf("got error %v, want %v", err, errInvalidTaskNumber)
			}
		})
	}

	t.Run("interactive picker when no args and no id", func(t *testing.T) {
		got, err := resolveTaskTarget(false, "", nil, "list-1", "Work", taskResolverDeps{
			list: func(string) ([]*tasks.Task, error) { return items, nil },
			pick: func(gotItems []*tasks.Task, title string) (int, error) {
				if len(gotItems) != 2 || title != "Work" {
					t.Fatalf("unexpected pick args: len=%d title=%q", len(gotItems), title)
				}
				return 0, nil
			},
		})
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if got.Id != "id-1" {
			t.Fatalf("got task %q, want %q", got.Id, "id-1")
		}
	})
}

func TestIDFlagRegistration(t *testing.T) {
	withID := []string{"done", "undo", "rm", "update", "info"}
	for _, name := range withID {
		cmd, _, err := tasksCmd.Find([]string{name})
		if err != nil {
			t.Fatalf("failed to find subcommand %q: %v", name, err)
		}
		if cmd.Flags().Lookup("id") == nil {
			t.Errorf("expected --id flag on `tasks %s`", name)
		}
	}

	withoutID := []string{"view", "add", "clear"}
	for _, name := range withoutID {
		cmd, _, err := tasksCmd.Find([]string{name})
		if err != nil {
			t.Fatalf("failed to find subcommand %q: %v", name, err)
		}
		if cmd.Flags().Lookup("id") != nil {
			t.Errorf("did not expect --id flag on `tasks %s`", name)
		}
	}
}

func TestWriteTasksJSONIncludesID(t *testing.T) {
	input := []*tasks.Task{
		{
			Id:     "MTIzNDU2Nzg5",
			Title:  "Finish report",
			Notes:  "Q4 analysis",
			Status: "needsAction",
			Due:    "2026-12-25T00:00:00.000Z",
		},
	}

	var buf bytes.Buffer
	if err := writeTasksJSON(&buf, input); err != nil {
		t.Fatalf("writeTasksJSON failed: %v", err)
	}

	var decoded []TaskOutput
	if err := json.Unmarshal(buf.Bytes(), &decoded); err != nil {
		t.Fatalf("unmarshal failed: %v\nraw: %s", err, buf.String())
	}
	if len(decoded) != 1 {
		t.Fatalf("got %d tasks, want 1", len(decoded))
	}
	if decoded[0].ID != "MTIzNDU2Nzg5" {
		t.Fatalf("got ID %q, want %q", decoded[0].ID, "MTIzNDU2Nzg5")
	}
	if decoded[0].Number != 1 || decoded[0].Title != "Finish report" || decoded[0].Status != "pending" {
		t.Fatalf("unexpected task output: %+v", decoded[0])
	}
}

func TestWriteTasksJSONEmptyIsArray(t *testing.T) {
	var buf bytes.Buffer
	if err := writeTasksJSON(&buf, nil); err != nil {
		t.Fatalf("writeTasksJSON failed: %v", err)
	}
	if strings.TrimSpace(buf.String()) != "[]" {
		t.Fatalf("got %q, want []", buf.String())
	}
}

func TestWriteTasksCSVIncludesID(t *testing.T) {
	input := []*tasks.Task{
		{
			Id:     "task-csv-id",
			Title:  "Buy milk",
			Notes:  "2%",
			Status: "completed",
		},
	}

	var buf bytes.Buffer
	if err := writeTasksCSV(&buf, input); err != nil {
		t.Fatalf("writeTasksCSV failed: %v", err)
	}

	rows, err := csv.NewReader(&buf).ReadAll()
	if err != nil {
		t.Fatalf("read csv failed: %v", err)
	}
	if len(rows) != 2 {
		t.Fatalf("got %d rows, want 2", len(rows))
	}
	wantHeader := []string{"No", "Title", "Description", "Status", "Due", "ID"}
	for i, col := range wantHeader {
		if rows[0][i] != col {
			t.Fatalf("header[%d] = %q, want %q", i, rows[0][i], col)
		}
	}
	if rows[1][5] != "task-csv-id" {
		t.Fatalf("row ID = %q, want %q", rows[1][5], "task-csv-id")
	}
}
