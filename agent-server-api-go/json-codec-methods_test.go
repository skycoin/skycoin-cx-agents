package agentserverapi

import (
	"testing"

	"github.com/skycoin/skycoin-cx-agents/jsoncodec-go/jsoncodecequal"
)

// The generated JSON methods read and write what encoding/json does.
func TestFunctionalJSONCodecMatchesEncodingJSON(t *testing.T) {
	jsoncodecequal.Check(t,
		new(Agent),
		new(Backend),
		new(Cache),
		new(CacheCleared),
		new(Check),
		new(CheckStart),
		new(CheckValues),
		new(Deleted),
		new(Error),
		new(FileEntry),
		new(FileWritten),
		new(Operation),
		new(Replay),
		new(ReplayDiffer),
		new(ReplayStart),
		new(ReplayTurn),
		new(RevertChange),
		new(RevertRequest),
		new(RevertResult),
		new(Run),
		new(RunResume),
		new(RunSend),
		new(RunSent),
		new(RunStart),
		new(RunStop),
		new(RunSummary),
		new(Sandbox),
		new(SandboxCreate),
		new(SandboxDeleted),
		new(Server),
		new(Totals),
		new(Turn),
		new(TurnFailureEvent),
	)
}
