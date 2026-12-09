// Package task is the sample module. Copy this folder to start a new
// feature: model, dto, repository, service, handler, routes, test.
package task

import "time"

// Task is one row of the tasks table.
type Task struct {
	ID        int64     `json:"id"`
	Title     string    `json:"title"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}
