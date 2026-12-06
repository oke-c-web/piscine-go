# piscine-go

My solutions to the Go piscine: an intensive Go track where every exercise is implemented
from scratch against a fixed function signature, with no external dependencies.

## What's inside

### Function exercises

Each file is one exercise, written against the exact signature the track requires.

`abort.go` · `activebits.go` · `alphacount.go` · `basicjoin.go` · `capitalize.go` ·
`collatzcountdown.go` · `compare.go` · `concat.go` · `descendappendrange.go` ·
`descendcomb.go` · `divmod.go` · `fibonacci.go` · `firstrune.go` · `index.go` ·
`isalpha.go` · `islower.go` · `isnumeric.go` · `isprintable.go` · `isupper.go` ·
`iterativefactorial.go` · `iterativepower.go` · `join.go` · `jumpover.go` ·
`lastrune.go` · `loafofbread.go` · `max.go` · `nrune.go` · `pointone.go`

The range covers string and rune handling, recursion versus iteration, bit counting,
number theory, pointers and slice manipulation.

### Subprograms

Small runnable programs, each in its own folder:

- `boolean/` prints the boolean value of an integer
- `displayfile/` reads a file and prints it to standard output
- `fixthemain/` repairs a deliberately broken Go program
- `pilot/` a struct exercise
- `point/` pointer exercises

### Shell exercises

`hello.sh` · `countfiles.sh` · `myfamily.sh` · `mastertheLS.sh` · `lookagain.sh`

File listing, counting, filtering and output formatting from the command line.

## Running an exercise

The module is named `piscine`, so any subprogram runs from the repository root:

```bash
go run boolean/main.go
```

The function exercises are libraries rather than programs. To try one, call it from a
scratch file in the same package:

```go
package main

import "fmt"

func main() {
    fmt.Println(Capitalize("hello world"))
}
```

## Built with

Go 1.22.2, standard library only. The shell exercises use POSIX shell.
