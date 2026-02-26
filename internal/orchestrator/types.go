package orchestrator

// Request represents a request to the orchestrator
type Request struct {
	UserRequest string
	Context     string
}

// Result contains the final orchestrator result
type Result struct {
	POOutput       string // Product Owner analysis
	DeveloperCode  string // Developer implementation
	CustomerReview string // Customer validation
	Success        bool   // Overall success
	TotalTokens    int32  // Total tokens used
}
