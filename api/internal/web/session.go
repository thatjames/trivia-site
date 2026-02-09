package web

type SessionRequestDTO struct {
	SessionInvite string `json:"sessionInvite"`
	Username      string `json:"username"`
}

type SessionResponseDTO struct {
	SessionId     string   `json:"sessionId"`
	ExistingUsers []string `json:"existingUsers"`
}
