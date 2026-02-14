package web

type SessionRequestDTO struct {
	SessionInvite string `json:"sessionInvite"`
	Username      string `json:"username"`
}

type SessionResponseDTO struct {
	SessionId     string   `json:"sessionId"`
	ExistingUsers []string `json:"existingUsers"`
}

type SessionCreateRequestDTO struct {
	Username string `json:"username"`
}

type SessionCreateResponseDTO struct {
	SessionId string `json:"sessionId"`
	JoinUrl   string `json:"joinUrl"`
}
