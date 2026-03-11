package storage

import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"sync"
	"time"

	"isoguard/internal/model"
)

// DataStore 内存数据持久层
type DataStore struct {
	Groups []model.Group `json:"groups"`
	Nodes  []model.Node  `json:"nodes"`
}

// Storage 工具存储类
type Storage struct {
	path string
	mu   sync.RWMutex
	data *DataStore
}

// NewStorage 创建存储
func NewStorage(path string) (*Storage, error) {
	s := &Storage{
		path: path,
		data: &DataStore{
			Groups: []model.Group{},
			Nodes:  []model.Node{},
		},
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return nil, err
	}

	if err := s.Load(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return s, nil
}

func (s *Storage) Load() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	_, err := os.Stat(s.path)
	if os.IsNotExist(err) {
		return nil
	}

	content, err := ioutil.ReadFile(s.path)
	if err != nil {
		return err
	}

	return json.Unmarshal(content, s.data)
}

func (s *Storage) Save() error {
	s.mu.RLock()
	defer s.mu.RUnlock()

	content, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(s.path, content, 0644)
}

// Group 操作
func (s *Storage) GetGroups() []model.Group {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Groups
}

func (s *Storage) AddGroup(g *model.Group) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g.CreatedAt = time.Now()
	g.UpdatedAt = g.CreatedAt
	s.data.Groups = append(s.data.Groups, *g)
	return nil
}

// Node 操作
func (s *Storage) GetNodes() []model.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.data.Nodes
}

func (s *Storage) AddNode(n *model.Node) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n.CreatedAt = time.Now()
	s.data.Nodes = append(s.data.Nodes, *n)
	return nil
}
