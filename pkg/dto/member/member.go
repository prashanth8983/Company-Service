package member

type InviteRequest struct {
	Email string `json:"email" binding:"required,email"`
}

type InviteResponse struct {
	InvitationID string `json:"invitationId"`
	Email        string `json:"email"`
	Message      string `json:"message"`
}

type MemberDTO struct {
	ID          string `json:"id"`
	UserID      string `json:"userId,omitempty"`
	Email       string `json:"email"`
	FirstName   string `json:"firstName,omitempty"`
	LastName    string `json:"lastName,omitempty"`
	Role        string `json:"role"` // owner, recruiter
	Status      string `json:"status"` // pending, approved
	InvitedAt   string `json:"invitedAt"`
	JoinedAt    string `json:"joinedAt,omitempty"`
}
