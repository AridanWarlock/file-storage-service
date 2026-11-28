package postgres

const (
	fileTable        = "file_metadata"
	fileID           = "id"
	fileOriginalName = "original_file_name"
	fileStoredName   = "stored_file_name"
	fileSize         = "file_size"
	fileMIMEType     = "mime_type"
	fileUploadedAt   = "upload_date"
	fileState        = "state"
	fileExpiresAt    = "expires_at"
)

var fileInsertColumns = []string{
	fileOriginalName, fileStoredName, fileSize, fileMIMEType, fileUploadedAt, fileState, fileExpiresAt,
}

var fileColumns = append([]string{fileID}, fileInsertColumns...)
