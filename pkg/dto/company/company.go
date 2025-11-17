package company

type CreateRequest struct {
	Name        string `json:"name" binding:"required"`
	Industry    string `json:"industry"`
	Website     string `json:"website"`
	Description string `json:"description"`
	LogoURL     string `json:"logoUrl"`
}

type UpdateRequest struct {
	Name        string `json:"name"`
	Industry    string `json:"industry"`
	Website     string `json:"website"`
	Description string `json:"description"`
	LogoURL     string `json:"logoUrl"`
}

type CompanyDTO struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Industry    string `json:"industry"`
	Website     string `json:"website"`
	Description string `json:"description"`
	LogoURL     string `json:"logoUrl"`
	CreatedBy   string `json:"createdBy"`
	CreatedAt   string `json:"createdAt"`
	UpdatedAt   string `json:"updatedAt"`
}

type StatsDTO struct {
	TotalMembers     int `json:"totalMembers"`
	ApprovedMembers  int `json:"approvedMembers"`
	PendingMembers   int `json:"pendingMembers"`
	TotalJobs        int `json:"totalJobs"`
	ActiveJobs       int `json:"activeJobs"`
	TotalApplications int `json:"totalApplications"`
}
