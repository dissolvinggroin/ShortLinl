package storage

import (
	"encoding/json"
	"os"
	"path/filepath"
	"shortlink/models"
	"sync"
)

const dataDir = "data"

type Storage struct {
	mu     sync.Mutex
	Users  []models.User  `json:"users"`
	Links  []models.Link  `json:"links"`
	Clicks []models.Click `json:"clicks"`
	Tags   []models.Tag   `json:"tags"`
}

func NewStorage() *Storage {
	s := &Storage{}
	s.ensureDataDir()
	s.Load()
	return s
}

func (s *Storage) ensureDataDir() {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		panic("storage: cannot create data dir: " + err.Error())
	}
}

func (s *Storage) filePath(name string) string {
	return filepath.Join(dataDir, name+".json")
}

func (s *Storage) Load() {
	s.Users = loadSlice[models.User](s.filePath("users"))
	s.Links = loadSlice[models.Link](s.filePath("links"))
	s.Clicks = loadSlice[models.Click](s.filePath("clicks"))
	s.Tags = loadSlice[models.Tag](s.filePath("tags"))
}

func (s *Storage) SaveAll() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	if err := saveSlice(s.filePath("users"), s.Users); err != nil {
		return err
	}
	if err := saveSlice(s.filePath("links"), s.Links); err != nil {
		return err
	}
	if err := saveSlice(s.filePath("clicks"), s.Clicks); err != nil {
		return err
	}
	if err := saveSlice(s.filePath("tags"), s.Tags); err != nil {
		return err
	}
	return nil
}

func loadSlice[T any](path string) []T {
	data, err := os.ReadFile(path)
	if err != nil {
		return []T{}
	}
	var items []T
	if err := json.Unmarshal(data, &items); err != nil {
		return []T{}
	}
	return items
}

func saveSlice[T any](path string, items []T) error {
	data, err := json.MarshalIndent(items, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ==================== USER CRUD ====================

func (s *Storage) NextUserID() int {
	maxID := 0
	for _, u := range s.Users {
		if u.ID > maxID {
			maxID = u.ID
		}
	}
	return maxID + 1
}

func (s *Storage) AddUser(u models.User) {
	s.mu.Lock()
	s.Users = append(s.Users, u)
	s.mu.Unlock()
	s.SaveAll()
}

func (s *Storage) UpdateUser(id int, username, email string) bool {
	s.mu.Lock()
	for i, u := range s.Users {
		if u.ID == id {
			s.Users[i].Username = username
			s.Users[i].Email = email
			s.mu.Unlock()
			s.SaveAll()
			return true
		}
	}
	s.mu.Unlock()
	return false
}

func (s *Storage) DeleteUser(id int) bool {
	s.mu.Lock()
	for i, u := range s.Users {
		if u.ID == id {
			s.Users = append(s.Users[:i], s.Users[i+1:]...)
			s.deleteUserLinks(id)
			s.mu.Unlock()
			s.SaveAll()
			return true
		}
	}
	s.mu.Unlock()
	return false
}

func (s *Storage) GetUserByID(id int) *models.User {
	for i := range s.Users {
		if s.Users[i].ID == id {
			copy := s.Users[i]
			return &copy
		}
	}
	return nil
}

// ==================== LINK CRUD ====================

func (s *Storage) NextLinkID() int {
	maxID := 0
	for _, l := range s.Links {
		if l.ID > maxID {
			maxID = l.ID
		}
	}
	return maxID + 1
}

func (s *Storage) AddLink(l models.Link) {
	s.mu.Lock()
	s.Links = append(s.Links, l)
	s.mu.Unlock()
	s.SaveAll()
}

func (s *Storage) UpdateLink(id int, originalURL, shortCode string) bool {
	s.mu.Lock()
	for i, l := range s.Links {
		if l.ID == id {
			s.Links[i].OriginalURL = originalURL
			s.Links[i].ShortCode = shortCode
			s.mu.Unlock()
			s.SaveAll()
			return true
		}
	}
	s.mu.Unlock()
	return false
}

func (s *Storage) DeleteLink(id int) bool {
	s.mu.Lock()
	for i, l := range s.Links {
		if l.ID == id {
			s.Links = append(s.Links[:i], s.Links[i+1:]...)
			s.deleteClicksByLinkID(id)
			s.deleteTagsByLinkID(id)
			s.mu.Unlock()
			s.SaveAll()
			return true
		}
	}
	s.mu.Unlock()
	return false
}

func (s *Storage) GetLinkByID(id int) *models.Link {
	for i := range s.Links {
		if s.Links[i].ID == id {
			copy := s.Links[i]
			return &copy
		}
	}
	return nil
}

func (s *Storage) GetLinkByShortCode(code string) *models.Link {
	for i := range s.Links {
		if s.Links[i].ShortCode == code {
			copy := s.Links[i]
			return &copy
		}
	}
	return nil
}

// ==================== CLICK CRUD ====================

func (s *Storage) NextClickID() int {
	maxID := 0
	for _, c := range s.Clicks {
		if c.ID > maxID {
			maxID = c.ID
		}
	}
	return maxID + 1
}

func (s *Storage) AddClick(c models.Click) {
	s.mu.Lock()
	s.Clicks = append(s.Clicks, c)
	s.mu.Unlock()
	s.SaveAll()
}

func (s *Storage) GetClicksByLinkID(linkID int) []models.Click {
	var result []models.Click
	for _, c := range s.Clicks {
		if c.LinkID == linkID {
			result = append(result, c)
		}
	}
	return result
}

func (s *Storage) deleteClicksByLinkID(linkID int) {
	var filtered []models.Click
	for _, c := range s.Clicks {
		if c.LinkID != linkID {
			filtered = append(filtered, c)
		}
	}
	s.Clicks = filtered
}

// ==================== TAG CRUD ====================

func (s *Storage) NextTagID() int {
	maxID := 0
	for _, t := range s.Tags {
		if t.ID > maxID {
			maxID = t.ID
		}
	}
	return maxID + 1
}

func (s *Storage) AddTag(t models.Tag) {
	s.mu.Lock()
	s.Tags = append(s.Tags, t)
	s.mu.Unlock()
	s.SaveAll()
}

func (s *Storage) DeleteTag(id int) bool {
	s.mu.Lock()
	for i, t := range s.Tags {
		if t.ID == id {
			s.Tags = append(s.Tags[:i], s.Tags[i+1:]...)
			s.mu.Unlock()
			s.SaveAll()
			return true
		}
	}
	s.mu.Unlock()
	return false
}

func (s *Storage) GetTagsByLinkID(linkID int) []models.Tag {
	var result []models.Tag
	for _, t := range s.Tags {
		if t.LinkID == linkID {
			result = append(result, t)
		}
	}
	return result
}

func (s *Storage) deleteTagsByLinkID(linkID int) {
	var filtered []models.Tag
	for _, t := range s.Tags {
		if t.LinkID != linkID {
			filtered = append(filtered, t)
		}
	}
	s.Tags = filtered
}

func (s *Storage) deleteUserLinks(userID int) {
	var keepLinks []models.Link
	var removedIDs []int
	for _, l := range s.Links {
		if l.UserID == userID {
			removedIDs = append(removedIDs, l.ID)
		} else {
			keepLinks = append(keepLinks, l)
		}
	}
	s.Links = keepLinks
	for _, id := range removedIDs {
		s.deleteClicksByLinkID(id)
		s.deleteTagsByLinkID(id)
	}
}
