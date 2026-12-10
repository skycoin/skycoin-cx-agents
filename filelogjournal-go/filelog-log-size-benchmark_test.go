package filelogjournal

import (
	"bytes"
	"compress/gzip"
	"fmt"
	"math/rand/v2"
	"strings"
	"testing"
)

// filelogSizeWorkload builds a redo-only log from the empty root.
type filelogSizeWorkload struct {
	workloadName string
	build        func(recorder *filelogSizeRecorder)
}

// filelogSizeRecorder records operations on a driver and a redo-only log.
type filelogSizeRecorder struct {
	t       testing.TB
	random  *rand.Rand
	driver  *FilelogDriver
	redoLog FilelogRedoOnlyLog
}

func (recorder *filelogSizeRecorder) record(operation FilelogOperation) {
	if err := recorder.redoLog.OperationRecord(recorder.driver, operation); err != nil {
		recorder.t.Fatalf("workload operation %s: %v", operation.Kind, err)
	}
}

func (recorder *filelogSizeRecorder) directoryCreate(directoryPath FilelogPathText) {
	recorder.record(FilelogOperation{Kind: FilelogOperationKindDirectoryCreate, DirectoryCreate: FilelogOperationDirectoryCreate{PathText: directoryPath, CreatedDirectory: FilelogDirectorySnapshot{PermissionCode: 0o755}}})
}

func (recorder *filelogSizeRecorder) fileCreate(filePath FilelogPathText, content []byte) {
	recorder.record(FilelogOperation{Kind: FilelogOperationKindFileCreate, FileCreate: FilelogOperationFileCreate{PathText: filePath, CreatedFile: FilelogFileSnapshot{Bytes: content, PermissionCode: 0o644}}})
}

// sourceText is a Go-like source file of lineCount lines.
func (recorder *filelogSizeRecorder) sourceText(lineCount int) []byte {
	var text strings.Builder
	text.WriteString("package workload\n\n")
	for lineIndex := range lineCount {
		switch recorder.random.IntN(6) {
		case 0:
			fmt.Fprintf(&text, "func step%d(count int) int {\n", lineIndex)
		case 1:
			text.WriteString("}\n")
		case 2:
			fmt.Fprintf(&text, "\t// step %d keeps the running total below %d\n", lineIndex, recorder.random.IntN(1000))
		default:
			fmt.Fprintf(&text, "\ttotal%d := count*%d + %d\n", recorder.random.IntN(50), recorder.random.IntN(100), recorder.random.IntN(1000))
		}
	}
	return []byte(text.String())
}

// sourceEdit changes one to three lines of a file, as an agent edit does.
func (recorder *filelogSizeRecorder) sourceEdit(filePath FilelogPathText) {
	file, err := recorder.driver.FileSnapshotRead(filePath)
	if err != nil {
		recorder.t.Fatal(err)
	}
	lines := FilelogTextLinesSplit(file.Bytes)
	lineIndex := recorder.random.IntN(len(lines))
	var edited []FilelogTextLineText
	edited = append(edited, lines[:lineIndex]...)
	switch recorder.random.IntN(3) {
	case 0:
		edited = append(edited, FilelogTextLineText(fmt.Sprintf("\tlog.Printf(\"step %d reached\")\n", recorder.random.IntN(1000))))
		edited = append(edited, lines[lineIndex:]...)
	case 1:
		end := min(len(lines), lineIndex+1+recorder.random.IntN(3))
		for changedIndex := lineIndex; changedIndex < end; changedIndex++ {
			edited = append(edited, FilelogTextLineText(strings.Replace(string(lines[changedIndex]), "count", "limit", 1)))
		}
		edited = append(edited, lines[end:]...)
	default:
		edited = append(edited, lines[lineIndex+1:]...)
	}
	recorder.record(FilelogOperation{Kind: FilelogOperationKindFileTextDeltaApply, FileTextDeltaApply: FilelogOperationFileTextDeltaApply{
		PathText: filePath,
		Hunks:    FilelogTextDeltaHunksCompute(file.Bytes, []byte(filelogTestLinesJoin(edited))),
	}})
}

// logEntryBytes is one binary log entry: a time delta, a level and a
// templated text with a number, as a structured logger writes.
func (recorder *filelogSizeRecorder) logEntryBytes() []byte {
	templates := []string{"request served in %d us", "cache miss for key %d", "connection %d closed", "retry %d scheduled"}
	entry := []byte{byte(recorder.random.IntN(200)), byte(recorder.random.IntN(4))}
	return fmt.Appendf(entry, templates[recorder.random.IntN(len(templates))], recorder.random.IntN(100000))
}

var filelogSizeWorkloads = []filelogSizeWorkload{
	{"agent-session-text-edits", func(recorder *filelogSizeRecorder) {
		recorder.directoryCreate("/repo")
		var files []FilelogPathText
		for fileIndex := range 12 {
			filePath := FilelogPathText(fmt.Sprintf("/repo/file%d.go", fileIndex))
			recorder.fileCreate(filePath, recorder.sourceText(120))
			files = append(files, filePath)
		}
		for range 600 {
			recorder.sourceEdit(files[recorder.random.IntN(len(files))])
		}
	}},
	{"binary-log-appends", func(recorder *filelogSizeRecorder) {
		recorder.directoryCreate("/var")
		recorder.fileCreate("/var/app.log", nil)
		for range 2000 {
			recorder.record(FilelogOperation{Kind: FilelogOperationKindFileBytesAppend, FileBytesAppend: FilelogOperationFileBytesAppend{PathText: "/var/app.log", Bytes: recorder.logEntryBytes()}})
		}
	}},
	{"remove-heavy", func(recorder *filelogSizeRecorder) {
		recorder.directoryCreate("/data")
		var files []FilelogPathText
		for directoryIndex := range 3 {
			directoryPath := FilelogPathText(fmt.Sprintf("/data/part%d", directoryIndex))
			recorder.directoryCreate(directoryPath)
			for fileIndex := range 20 {
				filePath := directoryPath + FilelogPathText(fmt.Sprintf("/file%d.txt", fileIndex))
				recorder.fileCreate(filePath, recorder.sourceText(100))
				files = append(files, filePath)
			}
		}
		for range 200 {
			filePath := files[recorder.random.IntN(len(files))]
			file, _ := recorder.driver.FileSnapshotRead(filePath)
			removedCount := min(len(file.Bytes), 64+recorder.random.IntN(448))
			recorder.record(FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{PathText: filePath, OffsetIndex: recorder.random.IntN(len(file.Bytes) - removedCount + 1), RemovedByteCount: removedCount}})
		}
		for _, fileIndex := range recorder.random.Perm(20)[:15] {
			recorder.record(FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: files[fileIndex]}})
		}
		recorder.record(FilelogOperation{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: "/data/part1"}})
		recorder.record(FilelogOperation{Kind: FilelogOperationKindDirectoryRemove, DirectoryRemove: FilelogOperationDirectoryRemove{PathText: "/data"}})
	}},
	{"mixed", func(recorder *filelogSizeRecorder) {
		recorder.directoryCreate("/work")
		recorder.fileCreate("/work/app.log", nil)
		files := []FilelogPathText{}
		for fileIndex := range 6 {
			filePath := FilelogPathText(fmt.Sprintf("/work/file%d.go", fileIndex))
			recorder.fileCreate(filePath, recorder.sourceText(80))
			files = append(files, filePath)
		}
		created := len(files)
		for range 800 {
			fileIndex := recorder.random.IntN(len(files))
			filePath := files[fileIndex]
			file, _ := recorder.driver.FileSnapshotRead(filePath)
			switch choice := recorder.random.IntN(20); {
			case choice < 8:
				recorder.sourceEdit(filePath)
			case choice < 12:
				recorder.record(FilelogOperation{Kind: FilelogOperationKindFileBytesAppend, FileBytesAppend: FilelogOperationFileBytesAppend{PathText: "/work/app.log", Bytes: recorder.logEntryBytes()}})
			case choice < 14:
				recorder.record(FilelogOperation{Kind: FilelogOperationKindFileBytesInsert, FileBytesInsert: FilelogOperationFileBytesInsert{PathText: filePath, OffsetIndex: recorder.random.IntN(len(file.Bytes) + 1), Bytes: []byte("// inserted note\n")}})
			case choice < 16:
				removedCount := min(len(file.Bytes), 1+recorder.random.IntN(40))
				recorder.record(FilelogOperation{Kind: FilelogOperationKindFileBytesRemove, FileBytesRemove: FilelogOperationFileBytesRemove{PathText: filePath, OffsetIndex: recorder.random.IntN(len(file.Bytes) - removedCount + 1), RemovedByteCount: removedCount}})
			case choice == 16:
				target := FilelogPathText(fmt.Sprintf("/work/moved%d.go", created))
				created++
				recorder.record(FilelogOperation{Kind: FilelogOperationKindFileMove, FileMove: FilelogOperationFileMove{SourcePathText: filePath, TargetPathText: target}})
				files[fileIndex] = target
			case choice == 17:
				recorder.record(FilelogOperation{Kind: FilelogOperationKindFileModeSet, FileModeSet: FilelogOperationFileModeSet{PathText: filePath, PermissionCode: FilelogPermissionCode(0o600 + recorder.random.IntN(2)*0o155)}})
			case choice == 18 && len(files) > 3:
				recorder.record(FilelogOperation{Kind: FilelogOperationKindFileRemove, FileRemove: FilelogOperationFileRemove{PathText: filePath}})
				files = append(files[:fileIndex], files[fileIndex+1:]...)
			default:
				newPath := FilelogPathText(fmt.Sprintf("/work/new%d.go", created))
				created++
				recorder.fileCreate(newPath, recorder.sourceText(40))
				files = append(files, newPath)
			}
		}
	}},
}

// filelogSizeMeasurement is the encoded size of both logs of a workload.
type filelogSizeMeasurement struct {
	operationCount    int
	redoOnlyBytes     []byte
	redoUndoBytes     []byte
	redoOnlyGzipCount int
	redoUndoGzipCount int
}

func filelogGzipCount(t testing.TB, encoded []byte) int {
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

func filelogSizeMeasure(t testing.TB, workload filelogSizeWorkload) filelogSizeMeasurement {
	empty := FilelogDirectorySnapshot{PermissionCode: FilelogPermissionCodeRootDefault}
	driver, _ := FilelogDriverCreate(empty)
	recorder := &filelogSizeRecorder{t: t, random: rand.New(rand.NewPCG(7, 7)), driver: driver}
	workload.build(recorder)
	redoOnlyBytes, err := FilelogRedoOnlyLogEncode(recorder.redoLog)
	if err != nil {
		t.Fatal(err)
	}
	decoded, err := FilelogRedoOnlyLogDecode(redoOnlyBytes)
	if err != nil {
		t.Fatal(err)
	}
	buildDriver, _ := FilelogDriverCreate(empty)
	redoUndoLog, err := FilelogRedoUndoLogBuild(decoded, buildDriver)
	if err != nil {
		t.Fatal(err)
	}
	if buildDriver.StateHashBytes() != driver.StateHashBytes() {
		t.Fatal("the rebuilt redo/undo log ends in another state")
	}
	redoUndoBytes, err := FilelogRedoUndoLogEncode(redoUndoLog)
	if err != nil {
		t.Fatal(err)
	}
	return filelogSizeMeasurement{
		operationCount:    len(recorder.redoLog.Records),
		redoOnlyBytes:     redoOnlyBytes,
		redoUndoBytes:     redoUndoBytes,
		redoOnlyGzipCount: filelogGzipCount(t, redoOnlyBytes),
		redoUndoGzipCount: filelogGzipCount(t, redoUndoBytes),
	}
}

// TestFilelogLogSizeTable prints the encoded sizes of both logs, run it
// with go test -v -run TestFilelogLogSizeTable.
func TestFilelogLogSizeTable(t *testing.T) {
	var table strings.Builder
	table.WriteString("\n| workload | operations | redo-only bytes | redo/undo bytes | ratio | redo-only gzip | redo/undo gzip | gzip ratio |\n|---|---:|---:|---:|---:|---:|---:|---:|\n")
	for _, workload := range filelogSizeWorkloads {
		measured := filelogSizeMeasure(t, workload)
		if len(measured.redoUndoBytes) < len(measured.redoOnlyBytes) {
			t.Errorf("%s: the redo/undo log is smaller than the redo-only log", workload.workloadName)
		}
		fmt.Fprintf(&table, "| %s | %d | %d | %d | %.2f | %d | %d | %.2f |\n", workload.workloadName, measured.operationCount,
			len(measured.redoOnlyBytes), len(measured.redoUndoBytes), float64(len(measured.redoUndoBytes))/float64(len(measured.redoOnlyBytes)),
			measured.redoOnlyGzipCount, measured.redoUndoGzipCount, float64(measured.redoUndoGzipCount)/float64(measured.redoOnlyGzipCount))
	}
	t.Log(table.String())
}

// BenchmarkFilelogLogSize times the rebuild of each workload's redo/undo
// log and reports both sizes as metrics.
func BenchmarkFilelogLogSize(b *testing.B) {
	for _, workload := range filelogSizeWorkloads {
		b.Run(workload.workloadName, func(b *testing.B) {
			measured := filelogSizeMeasure(b, workload)
			redoOnlyLog, err := FilelogRedoOnlyLogDecode(measured.redoOnlyBytes)
			if err != nil {
				b.Fatal(err)
			}
			for b.Loop() {
				driver, _ := FilelogDriverCreate(FilelogDirectorySnapshot{PermissionCode: FilelogPermissionCodeRootDefault})
				if _, err := FilelogRedoUndoLogBuild(redoOnlyLog, driver); err != nil {
					b.Fatal(err)
				}
			}
			b.ReportMetric(float64(measured.operationCount), "operations")
			b.ReportMetric(float64(len(measured.redoOnlyBytes)), "redo-only-bytes")
			b.ReportMetric(float64(len(measured.redoUndoBytes)), "redo-undo-bytes")
			b.ReportMetric(float64(measured.redoOnlyGzipCount), "redo-only-gzip-bytes")
			b.ReportMetric(float64(measured.redoUndoGzipCount), "redo-undo-gzip-bytes")
		})
	}
}
