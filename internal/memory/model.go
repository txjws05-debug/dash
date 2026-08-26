package memory

import "time"

// MemoryType classifies the kind of memory entry.
type MemoryType string

const (
	TypeFact       MemoryType = "fact"
	TypePreference MemoryType = "preference"
	TypeEntity     MemoryType = "entity"
	TypeRelation   MemoryType = "relation"
)

// Memory is the core data model representing a single structured fact.
type Memory struct {
	Key        string     `json:"key"`
	Value      string     `json:"value"`
	Type       MemoryType `json:"type"`
	Source     string     `json:"source"`
	SourceLine int        `json:"source_line,omitempty"`
	Confidence float64    `json:"confidence"`
	CreatedAt  time.Time  `json:"created_at"`
	UpdatedAt  time.Time  `json:"updated_at"`
}

// HistoryEntry records a value change for audit trail.
type HistoryEntry struct {
	ID         int       `json:"id"`
	MemoryKey  string    `json:"memory_key"`
	OldValue   string    `json:"old_value,omitempty"`
	NewValue   string    `json:"new_value"`
	ChangedAt  time.Time `json:"changed_at"`
}
