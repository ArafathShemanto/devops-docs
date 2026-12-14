// Package audit keeps a record of who changed what in the shop. A record is
// only ever added: never changed, never deleted.
package audit

import (
	"time"

	"gorm.io/gorm"
)

// Entry is one thing that happened.
type Entry struct {
	ActorID    int64          // who did it; 0 = the system itself
	Action     string         // what, as "thing.verb": user.role_changed
	TargetType string         // what it was done to: user, order, product
	TargetID   int64          // and which one
	Details    map[string]any // the change, e.g. {"from": "staff", "to": "manager"}
}

// Record is one row of the audit_logs table (00008_audit_logs.sql).
type Record struct {
	ID         int64
	ActorID    *int64 // NULL = the system
	Action     string
	TargetType string
	TargetID   int64
	Details    map[string]any `gorm:"serializer:json"` // a JSONB column
	CreatedAt  time.Time
}

func (Record) TableName() string { return "audit_logs" }

// Log writes e in tx, the caller's transaction. The record and the change
// it describes are saved together or not at all: no change without its
// record, no record of a change that rolled back.
func Log(tx *gorm.DB, e Entry) error {
	r := Record{Action: e.Action, TargetType: e.TargetType, TargetID: e.TargetID, Details: e.Details}
	if e.ActorID != 0 {
		r.ActorID = &e.ActorID
	}
	if r.Details == nil {
		r.Details = map[string]any{}
	}
	return tx.Create(&r).Error
}
