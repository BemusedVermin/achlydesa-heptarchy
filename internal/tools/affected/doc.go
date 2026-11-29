// Command affected runs "go test" on only the packages a change can affect.
//
//	affected [--base REF] [--list] [FILE...]
//
// It takes the files changed since the merge base with REF (git diff REF...HEAD), plus any
// uncommitted or untracked files, and tests:
//
//   - each package that holds a changed file, and every package that imports it, directly or not;
//   - for a change under content/data, each package whose tests read ../content/data; for a change
//     under content/test, each package whose tests read ../content/test or import, directly or through
//     other packages' code, internal/content/contenttest. Nothing that merely imports them runs, since
//     their Go code has not changed;
//   - everything, if the change touches go.mod, go.sum, go.work, Taskfile.yml, .golangci.yml or
//     .github, or if no REF is given.
//
// Files named on the command line stand in for the git diff, to see what a change would run. Files
// that belong to no package (docs, tasks) select nothing. --list prints the selected packages
// instead of testing them. CI and agents use this ("task check-ci"); "task check" tests everything.
package main
