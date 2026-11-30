# taskcli

A small command-line to-do list. Tasks are saved to `~/.taskcli.json`, so they are still there next time you run it.

## Setup

```bash
git clone git@github.com:namansahu2606/taskcli.git
cd taskcli
go build
```

## Usage

```bash
taskcli add "<title>"                       # add a task with the next ID
taskcli list [--filter=all|pending|done]    # show tasks (default: all)
taskcli complete <id>                       # mark a task done
taskcli delete <id>                         # remove a task
```

Example session:

```
$ taskcli add "Learn slices"
Added task 1

$ taskcli add "Finish Lab 8"
Added task 2

$ taskcli list
1 [ ] Learn slices
2 [ ] Finish Lab 8

$ taskcli complete 1
Completed task 1

$ taskcli list --filter=pending
2 [ ] Finish Lab 8

$ taskcli delete 2
Deleted task 2
```

Errors (empty title, unknown ID, bad filter) are printed to standard error and the program exits with code 1.

## Layout

```
taskcli/
├── main.go        parses arguments, calls the other packages, prints results
├── task/          Task and List types and the rules: Add, Complete, Delete, Filter
└── store/         Load and Save the task list as JSON
```

## Check and test

```bash
go vet ./...
go test ./...
go test -cover ./...
```
