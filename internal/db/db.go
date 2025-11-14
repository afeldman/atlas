package db

import (
	"os"
	"path/filepath"
	"time"

	simdb "github.com/sonyarouje/simdb"
)

type Message struct {
	IDentify     string    `json:"id"`
	Conversation string    `json:"conversation_id"`
	Role         string    `json:"role"`
	Content      string    `json:"content"`
	CreatedAt    time.Time `json:"created_at"`
	Command      string    `json:"command,omitempty"`
	FilePath     string    `json:"file_path,omitempty"`
	LineFocus    int       `json:"line_focus,omitempty"`
}

func (m Message) ID() (jsonField string, value any) {
	return "id", m.IDentify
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
	if m.IDentify == "" {
		m.IDentify = time.Now().UTC().Format("20060102T150405.000000000")
	}
	if m.CreatedAt.IsZero() {
		m.CreatedAt = time.Now().UTC()
	}
	return s.driver.Insert(m)
}

func (s *Store) GetLastMessages(conversation string, limit int) ([]Message, error) {
	if conversation == "" {
		conversation = "default"
	}
	var all []Message
	err := s.driver.Open(Message{}).Where("conversation_id", "=", conversation).Get().AsEntity(&all)
	if err != nil {
		return nil, err
	}
	if len(all) <= limit {
		return all, nil
	}
	return all[len(all)-limit:], nil
}
