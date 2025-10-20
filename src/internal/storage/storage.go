package storage

import (
	"errors"
	"sort"
	"sync"
	"time"
)

var (
	ErrUserNotFound        = errors.New("user not found")
	ErrCategoryNotFound    = errors.New("category not found")
	ErrRecordNotFound      = errors.New("record not found")
	ErrRecordFilterInvalid = errors.New("at least one filter parameter is required")
)

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Category struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Record struct {
	ID         int       `json:"id"`
	UserID     int       `json:"user_id"`
	CategoryID int       `json:"category_id"`
	Amount     float64   `json:"amount"`
	CreatedAt  time.Time `json:"created_at"`
}

type Store struct {
	mu sync.RWMutex

	nextUserID     int
	nextCategoryID int
	nextRecordID   int

	users      map[int]User
	categories map[int]Category
	records    map[int]Record
}

func NewStore() *Store {
	return &Store{
		nextUserID:     1,
		nextCategoryID: 1,
		nextRecordID:   1,
		users:          make(map[int]User),
		categories:     make(map[int]Category),
		records:        make(map[int]Record),
	}
}

func (s *Store) CreateUser(name string) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := User{ID: s.nextUserID, Name: name}
	s.users[user.ID] = user
	s.nextUserID++

	return user
}

func (s *Store) GetUser(id int) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	user, ok := s.users[id]
	if !ok {
		return User{}, ErrUserNotFound
	}

	return user, nil
}

func (s *Store) DeleteUser(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[id]; !ok {
		return ErrUserNotFound
	}

	delete(s.users, id)
	return nil
}

func (s *Store) ListUsers() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	users := make([]User, 0, len(s.users))
	for _, u := range s.users {
		users = append(users, u)
	}

	sort.Slice(users, func(i, j int) bool {
		return users[i].ID < users[j].ID
	})

	return users
}

func (s *Store) CreateCategory(name string) Category {
	s.mu.Lock()
	defer s.mu.Unlock()

	category := Category{ID: s.nextCategoryID, Name: name}
	s.categories[category.ID] = category
	s.nextCategoryID++

	return category
}

func (s *Store) DeleteCategory(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.categories[id]; !ok {
		return ErrCategoryNotFound
	}

	delete(s.categories, id)
	return nil
}

func (s *Store) ListCategories() []Category {
	s.mu.RLock()
	defer s.mu.RUnlock()

	categories := make([]Category, 0, len(s.categories))
	for _, c := range s.categories {
		categories = append(categories, c)
	}

	sort.Slice(categories, func(i, j int) bool {
		return categories[i].ID < categories[j].ID
	})

	return categories
}

func (s *Store) CreateRecord(userID, categoryID int, amount float64) (Record, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.users[userID]; !ok {
		return Record{}, ErrUserNotFound
	}

	if _, ok := s.categories[categoryID]; !ok {
		return Record{}, ErrCategoryNotFound
	}

	record := Record{
		ID:         s.nextRecordID,
		UserID:     userID,
		CategoryID: categoryID,
		Amount:     amount,
		CreatedAt:  time.Now().UTC(),
	}

	s.records[record.ID] = record
	s.nextRecordID++

	return record, nil
}

func (s *Store) GetRecord(id int) (Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	record, ok := s.records[id]
	if !ok {
		return Record{}, ErrRecordNotFound
	}

	return record, nil
}

func (s *Store) DeleteRecord(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if _, ok := s.records[id]; !ok {
		return ErrRecordNotFound
	}

	delete(s.records, id)
	return nil
}

func (s *Store) FilterRecords(userID *int, categoryID *int) ([]Record, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	if userID == nil && categoryID == nil {
		return nil, ErrRecordFilterInvalid
	}

	records := make([]Record, 0)
	for _, record := range s.records {
		if userID != nil && record.UserID != *userID {
			continue
		}
		if categoryID != nil && record.CategoryID != *categoryID {
			continue
		}
		records = append(records, record)
	}

	sort.Slice(records, func(i, j int) bool {
		return records[i].ID < records[j].ID
	})

	return records, nil
}
