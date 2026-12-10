package filelog

// FileLogOperationFileMove moves a file. TargetOverwrittenFile keeps a file
// it replaced. SourceReplacementFile, set only in an undo, goes at the source.
type FileLogOperationFileMove struct {
	SourcePathText        FileLogPathText      `json:"source_path"`
	TargetPathText        FileLogPathText      `json:"target_path"`
	TargetOverwrittenFile *FileLogFileSnapshot `json:"target_overwritten_file,omitempty"`
	SourceReplacementFile *FileLogFileSnapshot `json:"source_replacement_file,omitempty"`
}
