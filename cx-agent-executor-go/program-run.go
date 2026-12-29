package cxagentexecutor

import (
	"context"

	llmexecutor "github.com/skycoin/skycoin-cx-agents/llmexecutor-go"
)

// ProgramRunState is where a run stands for the person who looks after it.
type ProgramRunState string

const (
	ProgramRunStateStarted ProgramRunState = "started"
	// ProgramRunStateSuspended has a request that requires attention.
	ProgramRunStateSuspended ProgramRunState = "suspended"
	ProgramRunStateEnded     ProgramRunState = "ended"
)

// ProgramRun is what the cx-agent executor tells about a run.
type ProgramRun struct {
	ProgramRunGid   int64
	ProgramRunState ProgramRunState
	// ProgramRunExitCode counts once the run has ended.
	ProgramRunExitCode int
	// ProgramRunError is the error of a request that ended the run, nil without one.
	ProgramRunError *llmexecutor.Escalation
}

// programRunRow is one run of the executor.
type programRunRow struct {
	programRunRowProgramRun  ProgramRun
	programRunRowLlmExecutor *llmexecutor.Executor
	programRunRowStop        context.CancelFunc
	// programRunRowEnded is closed at the end of the run.
	programRunRowEnded chan struct{}
}
