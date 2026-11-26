package postgres

const (
	fileTable          = "file_metadata"
	fileID             = "id"
	fileOriginalName   = "original_file_name"
	fileStoredName     = "stored_file_name"
	fileSize           = "file_size"
	fileMIMEType       = "mime_type"
	fileUploadedAt     = "upload_date"
	fileContentColumns = fileOriginalName + ", " + fileStoredName + ", " + fileSize + ", " + fileMIMEType + ", " + fileUploadedAt
	fileColumns        = fileID + ", " + fileContentColumns
)
