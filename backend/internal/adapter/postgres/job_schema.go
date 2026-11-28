package postgres

const (
	jobTable       = "file_jobs"
	jobStorageID   = "storage_id"
	jobOperation   = "operation"
	jobAvailableAt = "available_at"
	jobToken       = "token"
)

var jobInsertColumns = []string{jobStorageID, jobOperation, jobAvailableAt}
var jobClaimColumns = []string{"j." + jobStorageID, "j." + jobOperation, "j." + jobToken}
