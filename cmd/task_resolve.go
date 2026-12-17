package cmd

import (
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/BRO3886/gtasks/api"
	"github.com/BRO3886/gtasks/internal/utils"
	"github.com/manifoldco/promptui"
	"google.golang.org/api/tasks/v1"
)

var (
	errConflictingTaskTarget = errors.New("cannot use both --id and a positional task number")
	errEmptyTaskID           = errors.New("--id cannot be empty")
	errTooManyTaskArgs       = errors.New("expected at most one task number")
	errInvalidTaskNumber     = errors.New("incorrect task number")
	errTaskDeleted           = errors.New("task has already been deleted")
)

type taskResolverDeps struct {
	getByID func(tasklistID, taskID string) (*tasks.Task, error)
	list    func(tasklistID string) ([]*tasks.Task, error)
	pick    func(items []*tasks.Task, listTitle string) (int, error)
}

func resolveTaskTarget(
	idFlagSet bool,
	taskID string,
	args []string,
	listID string,
	listTitle string,
	deps taskResolverDeps,
) (*tasks.Task, error) {
	if idFlagSet && len(args) > 0 {
		return nil, errConflictingTaskTarget
	}
	if len(args) > 1 {
		return nil, errTooManyTaskArgs
	}

	if idFlagSet {
		trimmedID := strings.TrimSpace(taskID)
		if trimmedID == "" {
			return nil, errEmptyTaskID
		}
		t, err := deps.getByID(listID, trimmedID)
		if err != nil {
			return nil, fmt.Errorf("failed to find task %q: %w", trimmedID, err)
		}
		if t == nil {
			return nil, fmt.Errorf("task %q not found", trimmedID)
		}
		if t.Deleted {
			return nil, fmt.Errorf("task %q: %w", trimmedID, errTaskDeleted)
		}
		return t, nil
	}

	items, err := deps.list(listID)
	if err != nil {
		return nil, err
	}
	if len(items) == 0 {
		return nil, errors.New("no tasks found")
	}

	if len(args) == 1 {
		index, err := strconv.Atoi(args[0])
		if err != nil || index < 1 || index > len(items) {
			return nil, fmt.Errorf("%w: %q (valid range: 1-%d)", errInvalidTaskNumber, args[0], len(items))
		}
		return items[index-1], nil
	}

	picked, err := deps.pick(items, listTitle)
	if err != nil {
		return nil, err
	}
	if picked < 0 || picked >= len(items) {
		return nil, fmt.Errorf("%w: index %d out of range", errInvalidTaskNumber, picked)
	}
	return items[picked], nil
}

func resolveTaskFromAPI(
	srv *tasks.Service,
	idFlagSet bool,
	taskID string,
	args []string,
	listID string,
	listTitle string,
	listFn func(tasklistID string) ([]*tasks.Task, error),
) (*tasks.Task, error) {
	return resolveTaskTarget(idFlagSet, taskID, args, listID, listTitle, taskResolverDeps{
		getByID: func(tlID, tID string) (*tasks.Task, error) {
			return api.GetTaskInfo(srv, tlID, tID)
		},
		list: listFn,
		pick: pickTaskInteractive,
	})
}

func pickTaskInteractive(items []*tasks.Task, listTitle string) (int, error) {
	utils.Print("Tasks in %s:\n", listTitle)

	titles := make([]string, 0, len(items))
	for _, item := range items {
		titles = append(titles, item.Title)
	}

	prompt := promptui.Select{
		Label: "Select Task",
		Items: titles,
	}

	option, _, err := prompt.Run()
	if err != nil {
		return -1, err
	}
	return option, nil
}
