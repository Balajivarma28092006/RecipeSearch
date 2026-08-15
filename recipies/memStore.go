package recipies

import "errors"

var (
	Notfound = errors.New("not found")
)

type MemStore struct {
	list map[string]Recipie
}

func NewMemStore() *MemStore {
	list := make(map[string]Recipie)
	return &MemStore{
		list: list,
	}
}

func (m *MemStore) Add(name string, recipie Recipie) error {
	// for now dont bother checking for already there or not
	m.list[name] = recipie
	return nil
}

func (m *MemStore) Remove(name string) error {
	delete(m.list, name)
	return nil
}

func (m *MemStore) Get(name string) (Recipie, error) {
	if recipie, ok := m.list[name]; ok {
		return recipie, nil
	}
	return Recipie{}, Notfound
}

func (m *MemStore) List() ([]Recipie, error) {
	var ListofRecipies []Recipie
	for _, r := range m.list {
		ListofRecipies = append(ListofRecipies, r)
	}
	return ListofRecipies, nil
}

func (m *MemStore) Update(name string, recipie Recipie) error {
	if _, ok := m.list[name]; ok {
		m.list[name] = recipie
		return nil
	}
	return Notfound
}
