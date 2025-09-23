package response

type Response struct {
	Status  string      `json:"status"`  // "Success" or "Error"
	Message string      `json:"message"` // A human-readable message
	Data    interface{} `json:"data"`    // The actual data payload (can be null)
}
