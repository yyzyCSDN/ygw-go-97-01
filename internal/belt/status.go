package belt

import "coalconveyor/internal/model"

func (s *Service) Status(id string) (model.BeltStatus, error) {
	st, ok := s.store.Get(id)
	if !ok {
		return model.BeltStatus{}, model.BeltNotFound(id)
	}
	return st.Clone(), nil
}

func (s *Service) List() []model.BeltStatus {
	return s.store.List()
}

func (s *Service) Health() map[string]bool {
	out := make(map[string]bool)
	for _, st := range s.store.List() {
		out[st.ID] = s.driver.Healthy(st.ID)
	}
	return out
}

func (s *Service) Snapshot() map[string]model.BeltStatus {
	out := make(map[string]model.BeltStatus)
	for _, st := range s.store.List() {
		out[st.ID] = st.Clone()
	}
	return out
}
