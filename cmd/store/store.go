package store

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/spf13/viper"
)

type Store struct {
	Projects      []Project `json:"projects"`
	LastActive    *Project  `json:"last_active"`
	LastActiveId  int       `json:"last_active_id"`
	file          *os.File  `json:"-"`
	StoreFilePath string    `json:"-"`
}

type Project struct {
	Dir            string    `json:"dir"`
	EditedAt       time.Time `json:"edited_at"`
	LastEditedFile string    `json:"last_edited_file"`
}

type ShellArgs []string

func (s *Store) FindProjectIdByName(name string) int {
	for i, v := range s.Projects {
		if strings.Contains(name, v.Dir) {
			return i
		}
	}

	return -1
}

func (s *Store) UpdateProject(id int, editedFile string) {
	if s == nil {
		return
	}

	if id < 0 || id >= len(s.Projects) {
		return
	}

	p := s.Projects[id]

	s.Projects[id] = Project{
		LastEditedFile: editedFile,
		EditedAt:       time.Now(),
		Dir:            p.Dir,
	}
}

func (s *Store) OpenWithId(id int) ShellArgs {
	return open(s, &s.Projects[id], id)
}

func (s *Store) OpenLast() (ShellArgs, error) {
	p := s.LastActive
	if s.LastActive == nil {
		return nil, fmt.Errorf("cannot open last active file. specify an id")
	}

	return open(s, p, s.LastActiveId), nil
}

func open(s *Store, p *Project, id int) ShellArgs {
	editor := viper.GetString("editor")

	s.LastActive = &Project{
		LastEditedFile: p.LastEditedFile,
		Dir:            p.Dir,
		EditedAt:       time.Now(),
	}
	s.LastActiveId = id
	s.Projects[id] = *s.LastActive
	return []string{p.Dir, editor, p.LastEditedFile}
}

func (s *Store) Remove(id int) string {
	if s == nil {
		return ""
	}

	if id < 0 || id >= len(s.Projects) {
		return ""
	}

	tbd := s.Projects[id]
	if s.LastActive != nil && tbd.Dir == s.LastActive.Dir {
		s.LastActive = nil
		s.LastActiveId = -1
	}
	s.Projects = slices.Delete(s.Projects, id, id+1)

	return tbd.Dir
}

func (s *Store) Add(dir ...string) {
	if s == nil {
		return
	}
	for _, v := range dir {
		if slices.ContainsFunc(s.Projects, func(e Project) bool {
			return e.Dir == v
		}) {
			continue
		}

		p := Project{
			Dir:      v,
			EditedAt: time.Now(),
		}

		s.Projects = append(s.Projects, p)
	}
}

func (s *Store) Save() error {
	if s == nil || s.file == nil {
		return fmt.Errorf("An error occured while saving store.\n")
	}

	j, err := json.MarshalIndent(s, "", " ")
	if err != nil {
		return err
	}

	err = s.file.Truncate(0)
	if err != nil {
		return err
	}
	_, err = s.file.Seek(0, 0)
	if err != nil {
		return err
	}

	_, err = s.file.Write(j)
	if err != nil {
		return err
	}
	s.Close()

	return nil
}

func (s *Store) Close() {
	s.file.Close()
}

func Load() (*Store, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	storeDir := filepath.Join(home, ".local", "share", "ptrk")
	if err := os.MkdirAll(storeDir, 0755); err != nil {
		return nil, err
	}

	storeFile := filepath.Join(storeDir, "store.json")

	file, err := os.OpenFile(storeFile, os.O_RDWR|os.O_CREATE, 0644)
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(storeFile)
	if err != nil {
		return nil, err
	}

	var store Store
	if len(data) > 0 {
		if err := json.Unmarshal(data, &store); err != nil {
			return nil, err
		}
	}

	store.file = file
	store.StoreFilePath = storeFile
	return &store, nil
}
