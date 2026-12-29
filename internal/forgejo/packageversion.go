package forgejo

import (
	"fmt"
	"time"
)

type packageVersion struct {
	ID        int64     `json:"id"`
	Type      string    `json:"type"`
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	CreatedAt time.Time `json:"created_at"`
}

var _ fmt.Stringer = packageVersion{}

func (p packageVersion) String() string {
	return p.Name + ":" + p.Version
}
