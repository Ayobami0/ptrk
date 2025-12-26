package cmd

import (
	"fmt"
	"strings"

	str "github.com/Ayobami0/ptrk/cmd/store"
)

func printTracked(dir ...string) {
	printEval("add", dir...)
}

func printDeleted(dir string) {
	printEval("delete", dir)
}

func printTrackedList(curDirIdx int, p ...str.Project) {
	if len(p) == 0 {
		printEval("noshow")
		return
	}

	args := make([]string, 0, len(p)+1)
	args = append(args, fmt.Sprint(curDirIdx))

	for _, v := range p {
		args = append(args, v.Dir)
	}

	printEval("show", args...)
}

func printEval(cmd string, args ...string) {
	var c string

	switch cmd {
	case "show":
		c = "__print_show_tracked"
	case "noshow":
		c = "__print_show_no_tracked"
	case "add":
		c = "__print_add_track"
	case "delete":
		c = "__print_delete_track"
	case "open":
		c = "__open_project"
	}

	fmt.Println("__EVAL__", c, strings.Join(args, " "))
}
