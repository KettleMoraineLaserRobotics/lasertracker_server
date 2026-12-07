package internal

// The thought of a file for all types throughout the project seems like really unprofessional and sloppy, but it works and that is what matters.
// Readable and "clean" code is more important to me than standards.

import (
	"encoding/json"
	"time"
)

type Group struct {
	GroupName   string `json:"group_name"`
	EventKey    string `json:"event_key"`
	TeamNumber  int    `json:"team_number"`
	AvatarImage string `json:"avatar_image"`
	GroupKey    string `json:"group_key"`
}

type PublicMember struct { // Client-accessible member type, no passwords
	GroupKey    string `json:"group_key"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	Job         string `json:"job"`
	Role        string `json:"role"`
	Location    string `json:"location"`
	IsAdmin     bool   `json:"is_admin"`
}

type PrivateMember struct { // Server-only member type, with passwords
	GroupKey    string `json:"group_key"`
	Username    string `json:"username"`
	DisplayName string `json:"display_name"`
	PinHash     string `json:"pin_hash"`
	TokenVer    int    `json:"token_ver"`
	Job         string `json:"job"`
	Role        string `json:"role"`
	Location    string `json:"location"`
	IsAdmin     bool   `json:"is_admin"`
}

type LogEntry struct {
	GroupKey       string    `json:"group_key"`
	RequestingUser string    `json:"requesting_user"`
	ActionedUser   string    `json:"actioned_user"` // Required for cases where requesting user is not actioned user
	Action         string    `json:"action"`
	Timestamp      time.Time `json:"timestamp"`
}

type Battery struct {
	GroupKey    string    `json:"group_key"`
	Name        string    `json:"name"`
	Status      string    `json:"status"`
	MatchesUsed int       `json:"matches_used"`
	Notes       string    `json:"notes"`
	Timestamp   time.Time `json:"timestamp"`
}

type Match struct {
	Red1          int        `json:"red1"`
	Red2          int        `json:"red2"`
	Red3          int        `json:"red3"`
	Blue1         int        `json:"blue1"`
	Blue2         int        `json:"blue2"`
	Blue3         int        `json:"blue3"`
	MatchNum      int        `json:"match_num"`
	MatchKey      string     `json:"match_key"`
	EventKey      string     `json:"event_key"`
	PredictedTime *time.Time `json:"predicted_time,omitempty"`
	ActualTime    *time.Time `json:"actual_time,omitempty"`
	CompLevel     string     `json:"comp_level"`
	SetNumber     int        `json:"set_number"`
}

type Stream struct {
	Name string `json:"name"`
	URL  string `json:"url"`
	Date string `json:"date"`
	Type string `json:"type"`
}

type TrackedEvent struct {
	EventKey     string
	ETag         string
	LastPolled   *time.Time
	LastChanged  *time.Time
	NextPollAt   time.Time
	FailCount    int
	StartDate    *time.Time
	EndDate      *time.Time
	WebcastsJSON string
}

type GroupRef struct {
	GroupKey   string
	TeamNumber int
}

type PinChangeRequest struct {
	GroupKey string `json:"group_key"`
	Username string `json:"username"`
	NewPin   string `json:"new_pin"`
}

type Message struct {
	GroupKey  string          `json:"group_key"`
	Timestamp time.Time       `json:"timestamp"`
	InfoType  string          `json:"info_type"`
	Payload   json.RawMessage `json:"payload"`
	RequestID string          `json:"request_id,omitempty"`
}

type Alliance struct {
	EventKey   string `json:"event_key"`
	Red1       string `json:"red1"`
	Red2       string `json:"red2"`
	Red3       string `json:"red3"`
	Red4       string `json:"red4"`
	Blue1      string `json:"blue1"`
	Blue2      string `json:"blue2"`
	Blue3      string `json:"blue3"`
	Blue4      string `json:"blue4"`
	Eliminated bool   `json:"eliminated"`
}
