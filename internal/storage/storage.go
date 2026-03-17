package storage

import (
	"encoding/json"
	"isoguard/internal/model"
	"os"
	"path/filepath"
	"sync"
	"time"
)

type DataStore struct {
	Groups []model.Group `json:"groups"`
	Nodes  []model.Node  `json:"nodes"`
}
type Storage struct {
	path string
	mu   sync.RWMutex
	data *DataStore
}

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
	content, err := os.ReadFile(s.path)
	if err != nil {
		return err
	}
	return json.Unmarshal(content, s.data)
}
func (s *Storage) Save() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	content, err := json.MarshalIndent(s.data, "", "  ")
	if err != nil {
		return err
	}
	return atomicWriteFile(s.path, content, 0600)
}
func (s *Storage) GetGroups() []model.Group {
	s.mu.RLock()
	defer s.mu.RUnlock()
	groups := make([]model.Group, len(s.data.Groups))
	for i, g := range s.data.Groups {
		groups[i] = g
		if g.DNSServers != nil {
			groups[i].DNSServers = append([]string(nil), g.DNSServers...)
		}
		if g.SearchDomains != nil {
			groups[i].SearchDomains = append([]string(nil), g.SearchDomains...)
		}
	}
	return groups
}
func (s *Storage) AddGroup(g *model.Group) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	g.CreatedAt = time.Now()
	g.UpdatedAt = g.CreatedAt
	s.data.Groups = append(s.data.Groups, *g)
	return nil
}
func (s *Storage) GetNodes() []model.Node {
	s.mu.RLock()
	defer s.mu.RUnlock()
	nodes := make([]model.Node, len(s.data.Nodes))
	copy(nodes, s.data.Nodes)
	return nodes
}
func (s *Storage) AddNode(n *model.Node) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	n.CreatedAt = time.Now()
	s.data.Nodes = append(s.data.Nodes, *n)
	return nil
}

// DeleteNodeByGroupAndPublicKey removes one node and persists the change atomically.
// Returns the removed node and true when found.
func (s *Storage) DeleteNodeByGroupAndPublicKey(groupID, publicKey string) (model.Node, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i := range s.data.Nodes {
		n := s.data.Nodes[i]
		if n.GroupID != groupID || n.PublicKey != publicKey {
			continue
		}

		removed := n
		s.data.Nodes = append(s.data.Nodes[:i], s.data.Nodes[i+1:]...)

		content, err := json.MarshalIndent(s.data, "", "  ")
		if err != nil {
			s.data.Nodes = append(s.data.Nodes[:i], append([]model.Node{removed}, s.data.Nodes[i:]...)...)
			return model.Node{}, false, err
		}
		if err := atomicWriteFile(s.path, content, 0600); err != nil {
			s.data.Nodes = append(s.data.Nodes[:i], append([]model.Node{removed}, s.data.Nodes[i:]...)...)
			return model.Node{}, false, err
		}

		return removed, true, nil
	}

	return model.Node{}, false, nil
}

func atomicWriteFile(path string, data []byte, perm os.FileMode) error {
	dir := filepath.Dir(path)
	tmp, err := os.CreateTemp(dir, ".tmp-storage-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	defer os.Remove(tmpPath)

	if err := tmp.Chmod(perm); err != nil {
		_ = tmp.Close()
		return err
	}
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, path); err != nil {
		return err
	}

	parentDir, err := os.Open(dir)
	if err != nil {
		return nil
	}
	defer parentDir.Close()
	_ = parentDir.Sync()
	return nil
}
