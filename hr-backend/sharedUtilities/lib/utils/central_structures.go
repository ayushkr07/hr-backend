package utils

// Response of the Validation function
type ValidationResponse struct {
	Message       string
	Validity      bool
	InvalidFields map[string]string
}

// Response of a model with select query
type SelectModelResp struct {
	Data  []map[string]string `json:"Response_data"`
	Error error               `json:"error"`
}

// General response of an API, data to be defined at the service level for each api.
type ApiResponse struct {
	Status  int         `json:"status"`
	Message string      `json:"message"`
	Data    interface{} `json:"data"`
}

// Map to keep track of the apis which uses shared micro services and are migrated to PG
var PGMigratedAPIs = map[string]bool{
	"/go/api/v1/c2c/call": true,
}

// Structure Response for Writes in DB . Repush will be true if Insertion is falied i.e we have to process the packet again
type WriteDbOutput struct {
	ReturningId int   `json:"returningId,omitempty"`
	Error       error `json:"error,omitempty"`
	Repush      bool  `json:"repush,omitempty"`
}
