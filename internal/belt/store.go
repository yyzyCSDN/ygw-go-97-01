package belt

import (
	"sort"
	"sync"

	"coalconveyor/internal/model"
)

type Store interface {
	Get(id string) (*model.BeltStatus, bool)
	List() []model.BeltStatus
	IDs() []string
	Update(id string, fn func(*model.BeltStatus) error) error
}

type MemStore struct {
	mu   sync.RWMutex
	byID map[string]*model.BeltStatus
}

func NewMemStore(ids []string) *MemStore {
	m := &MemStore{byID: make(map[string]*model.BeltStatus, len(ids))}
	for _, id := range ids {
		m.byID[id] = &model.BeltStatus{ID: id, State: model.BeltIdle}
	}
	return m
}

func (m *MemStore) Get(id string) (*model.BeltStatus, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	st, ok := m.byID[id]
	if !ok {
		return nil, false
	}
	clone := st.Clone()
	return &clone, true
}

func (m *MemStore) List() []model.BeltStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()
	out := make([]model.BeltStatus, 0, len(m.byID))
	for _, id := range sortedIDs(m.byID) {
		out = append(out, m.byID[id].Clone())
	}
	return out
}

func (m *MemStore) IDs() []string {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return sortedIDs(m.byID)
}

func (m *MemStore) Update(id string, fn func(*model.BeltStatus) error) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	st, ok := m.byID[id]
	if !ok {
		return model.BeltNotFound(id)
	}
	if err := fn(st); err != nil {
		return err
	}
	return nil
}

func sortedIDs(byID map[string]*model.BeltStatus) []string {
	ids := make([]string, 0, len(byID))
	for id := range byID {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	return ids
}
