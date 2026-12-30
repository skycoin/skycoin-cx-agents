package main

// A task made for one model error or CX deficit has a negative control,
// TASK.wrong.json: the plausible wrong answer, in the steps format of
// solution.json. Its checks must reject it, or the task cannot tell the
// error from a solution.

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// solutionApply plays the file calls of solution steps on spiffs as a
// scripted agent makes them. It returns the text of the last say step and
// whether a step called a code tool.
func solutionApply(steps [][]toolCall, spiffs string) (report string, ran bool, err error) {
	// "{{result N}}" in a call stands for result N of the step before, as
	// the stub gives it, and only a read_file result is used so.
	var previous []string
	for _, step := range steps {
		var results []string
		for _, call := range step {
			results = append(results, "")
			var fields struct {
				Path      string `json:"path"`
				Content   string `json:"content"`
				OldString string `json:"old_string"`
				NewString string `json:"new_string"`
			}
			switch call.ToolName {
			case "say":
				if err := json.Unmarshal(call.Input, &report); err != nil {
					return "", false, fmt.Errorf("say takes a string: %w", err)
				}
				continue
			case codeToolRunCx, codeToolCheck:
				ran = true
				continue
			case "list_dir":
				continue
			case "read_file":
			case "write_file", "edit_file", "mkdir":
			default:
				return "", false, fmt.Errorf("unknown tool %s", call.ToolName)
			}
			if err := json.Unmarshal(call.Input, &fields); err != nil {
				return "", false, fmt.Errorf("%s: %w", call.ToolName, err)
			}
			rel, found := strings.CutPrefix(fields.Path, "/spiffs/")
			path := filepath.Join(spiffs, filepath.FromSlash(rel))
			if !found || !strings.HasPrefix(path, spiffs+string(filepath.Separator)) {
				return "", false, fmt.Errorf("%s %s is not below /spiffs", call.ToolName, fields.Path)
			}
			if call.ToolName == "mkdir" {
				if err := os.Mkdir(path, 0o755); err != nil {
					return "", false, err
				}
				continue
			}
			if call.ToolName == "read_file" {
				fileBytes, _ := os.ReadFile(path)
				results[len(results)-1] = string(fileBytes)
				continue
			}
			for n, text := range previous {
				mark := fmt.Sprintf("{{result %d}}", n+1)
				fields.Content = strings.ReplaceAll(fields.Content, mark, text)
			}
			if call.ToolName == "edit_file" {
				fileBytes, err := os.ReadFile(path)
				if err != nil {
					return "", false, err
				}
				if n := strings.Count(string(fileBytes), fields.OldString); n != 1 || fields.OldString == "" {
					return "", false, fmt.Errorf("edit_file %s: the old text is there %d times", fields.Path, n)
				}
				fields.Content = strings.Replace(string(fileBytes), fields.OldString, fields.NewString, 1)
			}
			if err := os.WriteFile(path, []byte(fields.Content), 0o644); err != nil {
				return "", false, err
			}
		}
		previous = results
	}
	return report, ran, nil
}

// solutionJudge applies the steps of TASK.PART, solution.json or
// wrong.json, to the starting files and judges the result.
func solutionJudge(c *config, task, part string) (string, string, error) {
	stepsFileBytes, err := os.ReadFile(c.taskFile(task, part))
	if err != nil {
		return "", "", err
	}
	var steps [][]toolCall
	if err := json.Unmarshal(stepsFileBytes, &steps); err != nil {
		return "", "", fmt.Errorf("%s: %w", part, err)
	}
	work, err := os.MkdirTemp("", "codingbench-control-")
	if err != nil {
		return "", "", err
	}
	defer os.RemoveAll(work)
	if err := setupFiles(c, task, work); err != nil {
		return "", "", err
	}
	spiffs := filepath.Join(work, "spiffs")
	if err := os.Remove(filepath.Join(spiffs, "sessions")); err != nil {
		return "", "", err
	}
	report, ran, err := solutionApply(steps, spiffs)
	if err != nil {
		return "", "", fmt.Errorf("%s: %w", part, err)
	}
	solved, note := judge(c, task, spiffs, report, ran)
	return solved, note, nil
}

// negativeControlCheck judges the negative control of a task, which must
// fail. It returns the words a PASS line adds, or the problem.
func negativeControlCheck(c *config, task string) (string, string) {
	solved, _, err := solutionJudge(c, task, "wrong.json")
	switch {
	case errors.Is(err, os.ErrNotExist):
		return "", ""
	case err != nil:
		return "", "negative control: " + err.Error()
	case solved == "yes":
		return "", "the negative control wrong.json passes the checks"
	}
	return ", the negative control fails the checks", ""
}
