package storage

// touch переносит ключ в голову списка: это последнее обращение.
// Вызывающий код уже держит s.mu.
func (s *Store) touch(key string) {
	entry := s.data[key]
	if entry.elem != nil {
		s.lru.MoveToFront(entry.elem)
		entry.elem.Value = key
		return
	}
	entry.elem = s.lru.PushFront(key)
	s.data[key] = entry
}

// detach убирает ключ из списка, не удаляя его из мапы.
func (s *Store) detach(key string) {
	entry, ok := s.data[key]
	if !ok || entry.elem == nil {
		return
	}
	s.lru.Remove(entry.elem)
	entry.elem = nil
	s.data[key] = entry
}

// evict удаляет ключ в хвосте списка: к нему не обращались дольше всего.
func (s *Store) evict() {
	elem := s.lru.Back()
	if elem == nil {
		return
	}
	key := elem.Value.(string)
	value := ""
	if entry, ok := s.data[key]; ok {
		value = entry.value
	}
	s.lru.Remove(elem)
	delete(s.data, key)
	s.emit(key, "EXPIRE", value)
}

// makeRoom освобождает место под новый ключ, когда лимит задан и мапа заполнена.
// Если после загрузки снимка ключей больше лимита, лишние тоже вытесняются.
func (s *Store) makeRoom() {
	if s.maxSize <= 0 {
		return
	}
	for len(s.data) >= s.maxSize && s.lru.Len() > 0 {
		s.evict()
	}
}
