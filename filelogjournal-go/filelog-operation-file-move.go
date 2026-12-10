package filelogjournal

// FilelogOperationFileMove moves a file, replacing a file at the target.
// TargetOverwrittenFile keeps the replaced file, nil when there was none.
// SourceReplacementFile, set only by an inverse, is then created at the source.
type FilelogOperationFileMove struct {
	SourcePathText        FilelogPathText      `json:"source_path"`
	TargetPathText        FilelogPathText      `json:"target_path"`
	TargetOverwrittenFile *FilelogFileSnapshot `json:"target_overwritten_file,omitempty"`
	SourceReplacementFile *FilelogFileSnapshot `json:"source_replacement_file,omitempty"`
}
