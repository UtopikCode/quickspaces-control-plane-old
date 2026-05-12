package models

import "time"

type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}

type HealthResponse struct {
	Status string `json:"status"`
}

type StatusResponse struct {
	Service string `json:"service"`
	Version string `json:"version"`
	Debug   bool   `json:"debug"`
}

type OAuthTokenExchangeRequest struct {
	Code string `json:"code" form:"code"`
}

type OAuthCallbackResponse struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	ExpiresIn    int    `json:"expiresIn"`
}

type WorkspaceCreateRequest struct {
	Name        string `json:"name"`
	OwnerId     string `json:"ownerId"`
	Description string `json:"description,omitempty"`
}

type WorkspaceResponse struct {
	WorkspaceId string `json:"workspaceId"`
	Name        string `json:"name"`
	OwnerId     string `json:"ownerId"`
	Status      string `json:"status"`
	CreatedAt   string `json:"createdAt"`
}

type RunnerRegisterRequest struct {
	Name         string   `json:"name"`
	Capabilities []string `json:"capabilities,omitempty"`
}

type RunnerResponse struct {
	RunnerId      string `json:"runnerId"`
	Name          string `json:"name"`
	LastHeartbeat string `json:"lastHeartbeat"`
}

type EventResponse struct {
	EventId     string `json:"eventId"`
	WorkspaceId string `json:"workspaceId,omitempty"`
	RunnerId    string `json:"runnerId,omitempty"`
	Type        string `json:"type"`
	Message     string `json:"message"`
	Timestamp   string `json:"timestamp"`
}
