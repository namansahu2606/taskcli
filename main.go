package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"

	"github.com/namansahu2606/taskcli/store"
	"github.com/namansahu2606/taskcli/task"
)

const usage = `usage:
  taskcli add "<title>"
  taskcli list [--filter=all|pending|done]
  taskcli complete <id>
  taskcli delete <id>`

func main() {
	if err := run(os.Args[1:], os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string, out io.Writer) error {
	if len(args) == 0 {
		return errors.New("missing command\n" + usage)
	}

	path, err := store.DefaultPath()
	if err != nil {
		return err
	}
	list, err := store.Load(path)
	if err != nil {
		return err
	}

	switch cmd, rest := args[0], args[1:]; cmd {
	case "add":
		if len(rest) != 1 {
			return errors.New(`add needs exactly one title, e.g. taskcli add "Learn slices"`)
		}
		t, err := list.Add(rest[0])
		if err != nil {
			return err
		}
		if err := store.Save(path, list); err != nil {
			return err
		}
		fmt.Fprintf(out, "Added task %d\n", t.ID)

	case "list":
		fs := flag.NewFlagSet("list", flag.ContinueOnError)
		fs.SetOutput(io.Discard)
		filter := fs.String("filter", task.FilterAll, "all, pending or done")
		if err := fs.Parse(rest); err != nil {
			return fmt.Errorf("list: %w\n%s", err, usage)
		}
		tasks, err := list.Filter(*filter)
		if err != nil {
			return err
		}
		for _, t := range tasks {
			mark := " "
			if t.Done {
				mark = "x"
			}
			fmt.Fprintf(out, "%d [%s] %s\n", t.ID, mark, t.Title)
		}

	case "complete", "delete":
		if len(rest) != 1 {
			return fmt.Errorf("%s needs exactly one task ID, e.g. taskcli %s 1", cmd, cmd)
		}
		id, err := strconv.Atoi(rest[0])
		if err != nil {
			return fmt.Errorf("%q is not a valid task ID", rest[0])
		}
		if cmd == "complete" {
			err = list.Complete(id)
		} else {
			err = list.Delete(id)
		}
		if errors.Is(err, task.ErrNotFound) {
			return fmt.Errorf("no task with ID %d", id)
		}
		if err != nil {
			return err
		}
		if err := store.Save(path, list); err != nil {
			return err
		}
		if cmd == "complete" {
			fmt.Fprintf(out, "Completed task %d\n", id)
		} else {
			fmt.Fprintf(out, "Deleted task %d\n", id)
		}

	default:
		return fmt.Errorf("unknown command %q\n%s", cmd, usage)
	}
	return nil
}
