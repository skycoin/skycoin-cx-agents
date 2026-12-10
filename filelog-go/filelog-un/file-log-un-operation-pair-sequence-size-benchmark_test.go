package filelogun

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"

	filelogdriver "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-driver"
	filelogre "github.com/skycoin/skycoin-cx-agents/filelog-go/filelog-re"
)

// fileLogSizeWorkload builds a Re sequence from the empty root.
type fileLogSizeWorkload struct {
	workloadName string
	build        func(runner *fileLogSizeWorkloadRunner)
}

// fileLogSizeWorkloadRunner applies operations to a driver and a Re sequence.
type fileLogSizeWorkloadRunner struct {
	t          testing.TB
	random     *rand.Rand
	driver     *filelogdriver.FileLogDriver
	reSequence filelogre.FileLogReOperationSequence
}

func (runner *fileLogSizeWorkloadRunner) operationApply(operation filelogre.FileLogReOperation) {
	if err := runner.reSequence.OperationApplyAppend(runner.driver, operation); err != nil {
		runner.t.Fatalf("workload operation %s: %v", operation.Kind, err)
	}
}

func (runner *fileLogSizeWorkloadRunner) directoryCreate(directoryPath filelogdriver.FileLogPathText) {
	runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryCreate, DirectoryCreate: filelogre.FileLogReOperationDirectoryCreate{PathText: directoryPath, CreatedDirectory: filelogdriver.FileLogDirectorySnapshot{PermissionCode: 0o755}}})
}

func (runner *fileLogSizeWorkloadRunner) fileCreate(filePath filelogdriver.FileLogPathText, content []byte) {
	runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileCreate, FileCreate: filelogre.FileLogReOperationFileCreate{PathText: filePath, CreatedFile: filelogdriver.FileLogFileSnapshot{Bytes: content, PermissionCode: 0o644}}})
}

// sourceText is a Go-like source file of lineCount lines.
func (runner *fileLogSizeWorkloadRunner) sourceText(lineCount int) []byte {
	var text strings.Builder
	text.WriteString("package workload\n\n")
	for lineIndex := range lineCount {
		switch runner.random.IntN(6) {
		case 0:
			fmt.Fprintf(&text, "func step%d(count int) int {\n", lineIndex)
		case 1:
			text.WriteString("}\n")
		case 2:
			fmt.Fprintf(&text, "\t// step %d keeps the running total below %d\n", lineIndex, runner.random.IntN(1000))
		default:
			fmt.Fprintf(&text, "\ttotal%d := count*%d + %d\n", runner.random.IntN(50), runner.random.IntN(100), runner.random.IntN(1000))
		}
	}
	return []byte(text.String())
}

// sourceEdit changes one to three lines of a file, as an agent edit does.
func (runner *fileLogSizeWorkloadRunner) sourceEdit(filePath filelogdriver.FileLogPathText) {
	file, err := runner.driver.FileSnapshotRead(filePath)
	if err != nil {
		runner.t.Fatal(err)
	}
	lines := filelogre.FileLogTextLinesSplit(file.Bytes)
	lineIndex := runner.random.IntN(len(lines))
	var edited []filelogre.FileLogTextLineText
	edited = append(edited, lines[:lineIndex]...)
	switch runner.random.IntN(3) {
	case 0:
		edited = append(edited, filelogre.FileLogTextLineText(fmt.Sprintf("\tlog.Printf(\"step %d reached\")\n", runner.random.IntN(1000))))
		edited = append(edited, lines[lineIndex:]...)
	case 1:
		end := min(len(lines), lineIndex+1+runner.random.IntN(3))
		for changedIndex := lineIndex; changedIndex < end; changedIndex++ {
			edited = append(edited, filelogre.FileLogTextLineText(strings.Replace(string(lines[changedIndex]), "count", "limit", 1)))
		}
		edited = append(edited, lines[end:]...)
	default:
		edited = append(edited, lines[lineIndex+1:]...)
	}
	runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileTextDeltaApply, FileTextDeltaApply: filelogre.FileLogReOperationFileTextDeltaApply{
		PathText: filePath,
		Hunks:    filelogre.FileLogTextDeltaHunksCompute(file.Bytes, []byte(fileLogTestLinesJoin(edited))),
	}})
}

// logEntryBytes is one binary log entry: a time delta, a level and a
// templated text with a number, as a structured logger writes.
func (runner *fileLogSizeWorkloadRunner) logEntryBytes() []byte {
	templates := []string{"request served in %d us", "cache miss for key %d", "connection %d closed", "retry %d scheduled"}
	entry := []byte{byte(runner.random.IntN(200)), byte(runner.random.IntN(4))}
	return fmt.Appendf(entry, templates[runner.random.IntN(len(templates))], runner.random.IntN(100000))
}

var fileLogSizeWorkloads = []fileLogSizeWorkload{
	{"agent-session-text-edits", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/repo")
		var files []filelogdriver.FileLogPathText
		for fileIndex := range 12 {
			filePath := filelogdriver.FileLogPathText(fmt.Sprintf("/repo/file%d.go", fileIndex))
			runner.fileCreate(filePath, runner.sourceText(120))
			files = append(files, filePath)
		}
		for range 600 {
			runner.sourceEdit(files[runner.random.IntN(len(files))])
		}
	}},
	{"binary-log-appends", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/var")
		runner.fileCreate("/var/app.log", nil)
		for range 2000 {
			runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend{PathText: "/var/app.log", Bytes: runner.logEntryBytes()}})
		}
	}},
	{"remove-heavy", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/data")
		var files []filelogdriver.FileLogPathText
		for directoryIndex := range 3 {
			directoryPath := filelogdriver.FileLogPathText(fmt.Sprintf("/data/part%d", directoryIndex))
			runner.directoryCreate(directoryPath)
			for fileIndex := range 20 {
				filePath := directoryPath + filelogdriver.FileLogPathText(fmt.Sprintf("/file%d.txt", fileIndex))
				runner.fileCreate(filePath, runner.sourceText(100))
				files = append(files, filePath)
			}
		}
		for range 200 {
			filePath := files[runner.random.IntN(len(files))]
			file, _ := runner.driver.FileSnapshotRead(filePath)
			removedCount := min(len(file.Bytes), 64+runner.random.IntN(448))
			runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: filePath, OffsetIndex: runner.random.IntN(len(file.Bytes) - removedCount + 1), RemovedByteCount: removedCount}})
		}
		for _, fileIndex := range runner.random.Perm(20)[:15] {
			runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileRemove, FileRemove: filelogre.FileLogReOperationFileRemove{PathText: files[fileIndex]}})
		}
		runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: "/data/part1"}})
		runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindDirectoryRemove, DirectoryRemove: filelogre.FileLogReOperationDirectoryRemove{PathText: "/data"}})
	}},
	{"mixed", func(runner *fileLogSizeWorkloadRunner) {
		runner.directoryCreate("/work")
		runner.fileCreate("/work/app.log", nil)
		files := []filelogdriver.FileLogPathText{}
		for fileIndex := range 6 {
			filePath := filelogdriver.FileLogPathText(fmt.Sprintf("/work/file%d.go", fileIndex))
			runner.fileCreate(filePath, runner.sourceText(80))
			files = append(files, filePath)
		}
		created := len(files)
		for range 800 {
			fileIndex := runner.random.IntN(len(files))
			filePath := files[fileIndex]
			file, _ := runner.driver.FileSnapshotRead(filePath)
			switch choice := runner.random.IntN(20); {
			case choice < 8:
				runner.sourceEdit(filePath)
			case choice < 12:
				runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesAppend, FileBytesAppend: filelogre.FileLogReOperationFileBytesAppend{PathText: "/work/app.log", Bytes: runner.logEntryBytes()}})
			case choice < 14:
				runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesInsert, FileBytesInsert: filelogre.FileLogReOperationFileBytesInsert{PathText: filePath, OffsetIndex: runner.random.IntN(len(file.Bytes) + 1), Bytes: []byte("// inserted note\n")}})
			case choice < 16:
				removedCount := min(len(file.Bytes), 1+runner.random.IntN(40))
				runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileBytesRemove, FileBytesRemove: filelogre.FileLogReOperationFileBytesRemove{PathText: filePath, OffsetIndex: runner.random.IntN(len(file.Bytes) - removedCount + 1), RemovedByteCount: removedCount}})
			case choice == 16:
				target := filelogdriver.FileLogPathText(fmt.Sprintf("/work/moved%d.go", created))
				created++
				runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileMove, FileMove: filelogre.FileLogReOperationFileMove{SourcePathText: filePath, TargetPathText: target}})
				files[fileIndex] = target
			case choice == 17:
				runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileModeSet, FileModeSet: filelogre.FileLogReOperationFileModeSet{PathText: filePath, PermissionCode: filelogdriver.FileLogPermissionCode(0o600 + runner.random.IntN(2)*0o155)}})
			case choice == 18 && len(files) > 3:
				runner.operationApply(filelogre.FileLogReOperation{Kind: filelogre.FileLogReOperationKindFileRemove, FileRemove: filelogre.FileLogReOperationFileRemove{PathText: filePath}})
				files = append(files[:fileIndex], files[fileIndex+1:]...)
			default:
				newPath := filelogdriver.FileLogPathText(fmt.Sprintf("/work/new%d.go", created))
				created++
				runner.fileCreate(newPath, runner.sourceText(40))
				files = append(files, newPath)
			}
		}
	}},
}

// fileLogSizeMeasurement is the encoded size of both sequences of a workload.
type fileLogSizeMeasurement struct {
	operationCount int
	reBytes        []byte
	unBytes        []byte
	reGzipCount    int
	unGzipCount    int
}

func fileLogGzipCount(t testing.TB, encoded []byte) int {
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(encoded); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return compressed.Len()
}

func fileLogSizeMeasure(t testing.TB, workload fileLogSizeWorkload) fileLogSizeMeasurement {
	empty := filelogdriver.FileLogFileTreeEmptyCreate()
	driver, _ := filelogdriver.FileLogDriverCreate(empty)
	runner := &fileLogSizeWorkloadRunner{t: t, random: rand.New(rand.NewPCG(7, 7)), driver: driver}
	workload.build(runner)
	reBytes, err := filelogre.FileLogReOperationSequenceEncode(runner.reSequence)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := filelogre.FileLogReOperationSequenceDecode(reBytes)
	if err != nil {
		t.Fatal(err)
	}
	buildDriver, _ := filelogdriver.FileLogDriverCreate(empty)
	unSequence, err := FileLogUnOperationPairSequenceBuild(decoded, buildDriver)
	if err != nil {
		t.Fatal(err)
	}
	if buildDriver.FileTreeHashBytes() != driver.FileTreeHashBytes() {
		t.Fatal("the rebuilt Un sequence ends in another state")
	}
	unBytes, err := FileLogUnOperationPairSequenceEncode(unSequence)
	if err != nil {
		t.Fatal(err)
	}
	return fileLogSizeMeasurement{
		operationCount: len(runner.reSequence.Operations),
		reBytes:        reBytes,
		unBytes:        unBytes,
		reGzipCount:    fileLogGzipCount(t, reBytes),
		unGzipCount:    fileLogGzipCount(t, unBytes),
	}
}

// TestFileLogUnOperationPairSequenceSizeTable prints the encoded sizes of both sequences, run it
// with go test -v -run TestFileLogUnOperationPairSequenceSizeTable.
func TestFileLogUnOperationPairSequenceSizeTable(t *testing.T) {
	var table strings.Builder
	table.WriteString("\n| workload | operations | Re bytes | Un bytes | Un/Re | Re gzip bytes | Un gzip bytes | gzip Un/Re |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, workload := range fileLogSizeWorkloads {
		measured := fileLogSizeMeasure(t, workload)
		if len(measured.unBytes) < len(measured.reBytes) {
			t.Errorf("%s: the Un sequence is smaller than the Re sequence", workload.workloadName)
		}
		fmt.Fprintf(&table, "| %s | %d | %d | %d | %.2f | %d | %d | %.2f |\n", workload.workloadName, measured.operationCount,
			len(measured.reBytes), len(measured.unBytes), float64(len(measured.unBytes))/float64(len(measured.reBytes)),
			measured.reGzipCount, measured.unGzipCount, float64(measured.unGzipCount)/float64(measured.reGzipCount))
	}
	t.Log(table.String())
}

// BenchmarkFileLogUnOperationPairSequenceBuildSize times the rebuild of each workload's redo/undo
// log and reports both sizes as metrics.
func BenchmarkFileLogUnOperationPairSequenceBuildSize(b *testing.B) {
	for _, workload := range fileLogSizeWorkloads {
		b.Run(workload.workloadName, func(b *testing.B) {
			measured := fileLogSizeMeasure(b, workload)
			reSequence, err := filelogre.FileLogReOperationSequenceDecode(measured.reBytes)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				driver, _ := filelogdriver.FileLogDriverCreate(filelogdriver.FileLogFileTreeEmptyCreate())
				if _, err := FileLogUnOperationPairSequenceBuild(reSequence, driver); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(measured.operationCount), "operations")
			b.ReportMetric(float64(len(measured.reBytes)), "re-bytes")
			b.ReportMetric(float64(len(measured.unBytes)), "un-bytes")
			b.ReportMetric(float64(measured.reGzipCount), "re-gzip-bytes")
			b.ReportMetric(float64(measured.unGzipCount), "un-gzip-bytes")
		})
	}
}

func fileLogTestLinesJoin(lines []filelogre.FileLogTextLineText) string {
	var joined strings.Builder
	for _, line := range lines {
		joined.WriteString(string(line))
	}
	return joined.String()
}
