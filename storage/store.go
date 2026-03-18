package storage

import (
	"github.com/imerone/urlshortbackend/models"
)

type Store struct {
	urls      map[int]*models.URL
	codeIndex map[string]*models.URL
	nextID    int
}

func NewStore() *Store {
	return &Store{
		urls:      make(map[int]*models.URL),
		codeIndex: make(map[string]*models.URL),
		nextID:    1,
	}
}

func (s *Store) Add(url *models.URL) {
	url.ID = s.nextID
	s.urls[s.nextID] = url
	s.codeIndex[url.ShortCode] = url
	s.nextID++
}

func (s *Store) GetAll() []*models.URL {
	var result []*models.URL
	for _, u := range s.urls {
		result = append(result, u)
	}
	return result
}

func (s *Store) GetByCode(code string) (*models.URL, bool) {
	u, ok := s.codeIndex[code]
	return u, ok
}

func (s *Store) GetByID(id int) (*models.URL, bool) {
	u, ok := s.urls[id]
	return u, ok
}

func (s *Store) Delete(id int) bool {
	url, ok := s.urls[id]
	if !ok {
		return false
	}
	delete(s.codeIndex, url.ShortCode)
	delete(s.urls, id)
	return true
}

func (s *Store) IncrementClick(code string) {
	if u, ok := s.codeIndex[code]; ok {
		u.ClickCount++
	}
}
