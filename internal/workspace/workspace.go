package workspace

import (
	"errors"
	"time"
)

var ErrNotFound = errors.New("workspace not found")

type Workspace struct {
	ID        int64
	Name      string
	CreatedAt time.Time
}
