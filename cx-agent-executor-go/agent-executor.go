// Package cxagentexecutor is the cx-agent executor of the asynchronous mode of an
// LLM. It starts CX programs, each with an LLM executor of its own, and keeps the list
// of runs that require attention.
package cxagentexecutor

import (
	"context"
	"slices"
	"sync"

	cxprogramhost "github.com/skycoin/skycoin-cx-agents/cxprogramhost-go"
	llmexecutor "github.com/skycoin/skycoin-cx-agents/llmexecutor-go"
)

// AgentExecutor holds the runs it started. Any goroutine may call it.
type AgentExecutor struct {
	agentExecutorLlmOptions llmexecutor.ExecutorOptions
	agentExecutorMutex      sync.Mutex
	// agentExecutorRuns holds the run of gid n at n-1.
	agentExecutorRuns []*programRunRow
}

// AgentExecutorMake returns an executor whose runs send their requests by llmOptions.
// The executor sets ExecutorOptionsRunGid for each run, and
// ExecutorOptionsEscalationTake still gets every escalation.
func AgentExecutorMake(llmOptions llmexecutor.ExecutorOptions) *AgentExecutor {
	return &AgentExecutor{agentExecutorLlmOptions: llmOptions}
}

// AgentExecutorRunStart starts the CX program of arguments, as cxprogramhost.Run does,
// and returns its gid at once.
func (executor *AgentExecutor) AgentExecutorRunStart(arguments []string, runOptions cxprogramhost.RunOptions) (runGid int64) {
	stopParent := runOptions.RunOptionsStopContext
	if stopParent == nil {
		stopParent = context.Background()
	}
	row := &programRunRow{programRunRowEnded: make(chan struct{})}
	runOptions.RunOptionsStopContext, row.programRunRowStop = context.WithCancel(stopParent)
	executor.agentExecutorMutex.Lock()
	runGid = int64(len(executor.agentExecutorRuns) + 1)
	row.programRunRowProgramRun = ProgramRun{ProgramRunGid: runGid, ProgramRunState: ProgramRunStateStarted}
	llmOptions := executor.agentExecutorLlmOptions
	llmOptions.ExecutorOptionsRunGid = runGid
	llmOptions.ExecutorOptionsEscalationTake = func(escalation llmexecutor.Escalation) { executor.escalationTake(row, escalation) }
	row.programRunRowLlmExecutor = llmexecutor.ExecutorMake(llmOptions)
	runOptions.RunOptionsDecodeExecutor = row.programRunRowLlmExecutor
	executor.agentExecutorRuns = append(executor.agentExecutorRuns, row)
	executor.agentExecutorMutex.Unlock()
	go func() {
		exitCode := cxprogramhost.Run(arguments, runOptions)
		row.programRunRowLlmExecutor.CxAbiLlmDecodeExecutorOutputWaitEndFon()
		row.programRunRowStop()
		executor.agentExecutorMutex.Lock()
		row.programRunRowProgramRun.ProgramRunState = ProgramRunStateEnded
		row.programRunRowProgramRun.ProgramRunExitCode = exitCode
		executor.agentExecutorMutex.Unlock()
		close(row.programRunRowEnded)
	}()
	return runGid
}

func (executor *AgentExecutor) escalationTake(row *programRunRow, escalation llmexecutor.Escalation) {
	if escalation.EscalationKind == llmexecutor.EscalationKindError {
		executor.agentExecutorMutex.Lock()
		row.programRunRowProgramRun.ProgramRunError = &escalation
		executor.agentExecutorMutex.Unlock()
	}
	if executor.agentExecutorLlmOptions.ExecutorOptionsEscalationTake != nil {
		executor.agentExecutorLlmOptions.ExecutorOptionsEscalationTake(escalation)
	}
}

// programRunRowOf returns the row of runGid, nil for a gid of no run.
func (executor *AgentExecutor) programRunRowOf(runGid int64) *programRunRow {
	executor.agentExecutorMutex.Lock()
	defer executor.agentExecutorMutex.Unlock()
	if runGid < 1 || runGid > int64(len(executor.agentExecutorRuns)) {
		return nil
	}
	return executor.agentExecutorRuns[runGid-1]
}

// programRunOf returns what row is now.
func (executor *AgentExecutor) programRunOf(row *programRunRow) ProgramRun {
	attentionRequired := len(row.programRunRowLlmExecutor.ExecutorAttentionList()) > 0
	executor.agentExecutorMutex.Lock()
	defer executor.agentExecutorMutex.Unlock()
	programRun := row.programRunRowProgramRun
	if attentionRequired && programRun.ProgramRunState == ProgramRunStateStarted {
		programRun.ProgramRunState = ProgramRunStateSuspended
	}
	return programRun
}

// AgentExecutorRunList returns every run, the first started first.
func (executor *AgentExecutor) AgentExecutorRunList() []ProgramRun {
	executor.agentExecutorMutex.Lock()
	rows := slices.Clone(executor.agentExecutorRuns)
	executor.agentExecutorMutex.Unlock()
	programRuns := make([]ProgramRun, len(rows))
	for index, row := range rows {
		programRuns[index] = executor.programRunOf(row)
	}
	return programRuns
}

// AgentExecutorRunWait waits for the end of a run. False means that there is none.
func (executor *AgentExecutor) AgentExecutorRunWait(runGid int64) (ProgramRun, bool) {
	row := executor.programRunRowOf(runGid)
	if row == nil {
		return ProgramRun{}, false
	}
	<-row.programRunRowEnded
	return executor.programRunOf(row), true
}

// AgentExecutorRunStop stops a run, also a suspended one. False means that there is none.
func (executor *AgentExecutor) AgentExecutorRunStop(runGid int64) bool {
	row := executor.programRunRowOf(runGid)
	if row == nil {
		return false
	}
	row.programRunRowStop()
	return true
}

// AgentExecutorAttentionList returns every request that requires attention, by run.
func (executor *AgentExecutor) AgentExecutorAttentionList() []llmexecutor.Escalation {
	executor.agentExecutorMutex.Lock()
	rows := slices.Clone(executor.agentExecutorRuns)
	executor.agentExecutorMutex.Unlock()
	var escalations []llmexecutor.Escalation
	for _, row := range rows {
		escalations = append(escalations, row.programRunRowLlmExecutor.ExecutorAttentionList()...)
	}
	return escalations
}

// AgentExecutorRequestSendAgain sends a request again after somebody repaired the cause
// of its escalation. The run goes on from where it stood. False means that the request
// does not require attention.
func (executor *AgentExecutor) AgentExecutorRequestSendAgain(runGid int64, requestGid int64) bool {
	row := executor.programRunRowOf(runGid)
	return row != nil && row.programRunRowLlmExecutor.ExecutorRequestSendAgain(requestGid)
}
