package tracker

import (
	"io/fs"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/Ayobami0/ptrk/cmd/store"
	"github.com/fsnotify/fsnotify"
	"github.com/spf13/viper"
)

type Tracker struct {
	w         *fsnotify.Watcher
	sFilePath string
	lFilePath string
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

	w, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, err
	}

	w.Add(s.StoreFilePath)

	return &Tracker{w: w, sFilePath: s.StoreFilePath, l: l, lFilePath: "tracker.log"}, nil
}

func (t *Tracker) Start() {
	t.trackNewProjects()
	for e := range t.w.Events {
		switch e.Op {
		case fsnotify.Write:
			if e.Name == t.sFilePath {
				t.trackNewProjects()
			} else if strings.Contains(e.Name, t.lFilePath) {
				// PASS. Do not track log file during debug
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
	if t.l == nil {
		return
	}

	t.l.Println(v...)
}

func (t *Tracker) updateProject(fName string) error {
	t.wr.Lock()
	defer t.wr.Unlock()

	s, err := store.Load()
	if err != nil {
		t.log(err)
		return err
	}
	defer s.Close()

	surfix := filepath.Base(fName)

	pName := strings.TrimSuffix(fName, "/"+surfix)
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
		if v == t.sFilePath || v == t.lFilePath {
			continue
		}

		containsFunc := func(p store.Project) bool {
			return strings.HasPrefix(v, p.Dir)
		}

		if !slices.ContainsFunc(s.Projects, containsFunc) {
			err := t.w.Remove(v)
			if err != nil {
				t.log(err)
				continue
			}
		}
	}

	ignoreList := viper.GetStringSlice("ignore")
	ignoreList = append(ignoreList, ".git")

	for _, v := range s.Projects {
		t.walkRecussively(v.Dir, ignoreList)
	}

	t.log(t.w.WatchList())

	return nil
}

func (t *Tracker) walkRecussively(root string, ignoreList []string) {
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			t.log(err)
			return nil
		}

		if !d.IsDir() {
			return nil
		}

		if slices.Contains(ignoreList, d.Name()) {
			t.log("Ignoring", d.Name())
			return fs.SkipDir
		}

		err = t.w.Add(path)
		if err != nil {
			t.log(err)
		}

		return nil
	})

	if err != nil {
		t.log(err)
	}
}
