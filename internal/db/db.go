package db

import (
	"os"
	"path/filepath"
	"sort"
	"time"

	simdb "github.com/sonyarouje/simdb"
)

type Message struct {
	IDentity     string    `json:"id"`
	Conversation string    `json:"conversation_id"`
	Role         string    `json:"role"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	Command      string    `json:"command,omitempty"`
	FilePath     string    `json:"file_path,omitempty"`
	LineFocus    int       `json:"line_focus,omitempty"`
}

func (m Message) ID() (jsonField string, value any) {
	return "id", m.ID
}

type Store struct {
	driver *simdb.Driver
}

func OpenOrCreate(dir string) (*Store, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, err
	}
	path := filepath.Join(cwd, dir)
	if err := os.MkdirAll(path, 0o755); err != nil {
		return nil, err
	}
	d, err := simdb.New(path)
	if err != nil {
		return nil, err
	}
	return &Store{driver: d}, nil
}

func (s *Store) InsertMessage(m *Message) error {
	if m.IDentity == "" {
		m.IDentity = time.Now().UTC().Format("20060102T150405.000000000")
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	return s.driver.Insert(m)
}

func (s *Store) GetLastMessages(conversation string, limit int) ([]Message, error) {
	return s.ListMessages(conversation, "", limit)
}

// ListMessages loads messages optionally filtered by conversation and command,
// sorted by CreatedAt ascending. If limit == 0, all matching messages are returned.
func (s *Store) ListMessages(conversation, command string, limit int) ([]Message, error) {
	var all []Message
	if err := s.driver.Open(Message{}).Get().AsEntity(&all); err != nil {
		return nil, err
	}

	filtered := make([]Message, 0, len(all))
	for _, m := range all {
		if conversation != "" && m.Conversation != conversation {
			continue
		}
		if command != "" && m.Command != command {
			continue
		}
		filtered = append(filtered, m)
	}

	sort.Slice(filtered, func(i, j int) bool {
		return filtered[i].CreatedAt.Before(filtered[j].CreatedAt)
	})

	if limit > 0 && len(filtered) > limit {
		return filtered[len(filtered)-limit:], nil
	}
	return filtered, nil
}
