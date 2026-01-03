package tracker

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Ayobami0/ptrk/cmd/store"
	"github.com/fsnotify/fsnotify"
)

type Tracker struct {
	w         *fsnotify.Watcher
	sFilePath string
	l         *log.Logger
	wr        sync.RWMutex
}

func New(s *store.Store, debug bool) (*Tracker, error) {
	var l *log.Logger

	l = nil

	if debug {
		logOut, err := os.OpenFile("tracker.log", os.O_CREATE|os.O_APPEND|os.O_RDWR, 0644)
		if err != nil {
			return nil, err
		}
		l = log.New(logOut, "[TRACKER] ", log.Flags())
	}

	fmt.Println(os.Getenv("Env"))

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w.Add(s.StoreFilePath)

	return &Tracker{w: w, sFilePath: s.StoreFilePath, l: l}, nil
}

func (t *Tracker) Start() {
	t.trackNewProjects()
	for e := range t.w.Events {
		switch e.Op {
		case fsnotify.Write:
			if e.Name == t.sFilePath {
				t.trackNewProjects()
			} else {
				t.updateProject(e.Name)
			}
		}
	}
}

func (t *Tracker) Close() {
	t.w.Close()
}

func (t *Tracker) log(v ...any) {
	if t.l != nil {
		return
	}

	t.l.Println(v...)
}

func (t *Tracker) updateProject(fName string) error {
	t.wr.Lock()
	defer t.wr.Unlock()

	t.log(fName)
	s, err := store.Load()
	if err != nil {
		t.log(err)
		return err
	}
	defer s.Close()

	surfix := filepath.Base(fName)

	pName := strings.TrimSuffix(fName, surfix)
	pId := s.FindProjectIdByName(pName)
	if pId >= 0 {
		s.UpdateProject(pId, fName)
		t.log(pId)
		err := s.Save()
		if err != nil {
			t.l.Println(err)
		}
	}

	return nil
}

func (t *Tracker) trackNewProjects() error {
	t.wr.Lock()
	defer t.wr.Unlock()

	tstamp := time.Now()
	t.log("CHANGED STORE FILE: ", tstamp)
	s, err := store.Load()
	if err != nil {
		t.log(err)
		return err
	}
	defer s.Close()

	watchList := t.w.WatchList()

	for _, v := range watchList {
		containsFunc := func(p store.Project) bool {
			return p.Dir == v && v != t.sFilePath
		}

		if !slices.ContainsFunc(s.Projects, containsFunc) {
			err := t.w.Remove(v)
			if err != nil {
				t.log(err)
				continue
			}
		}
	}

	for _, v := range s.Projects {
		err := t.w.Add(v.Dir)
		if err != nil {
			t.log(err)
		}
	}
	return nil
}
