# META.md - Project Structure Guide

This document explains how our `lem-in` project is organized and why we chose this structure.

## What is this project?

We're building a program that simulates ants moving through tunnels to find the fastest way from start to finish. Think of it like a maze solver, but with multiple ants that need to avoid bumping into each other.

## How the folders are organized

### `/cmd/` - The main programs
This is where our actual programs live:
- `cmd/lem-in/main.go` - The main ant solver program
- `cmd/visualizer/main.go` - The bonus program that shows ants moving around

When you build the project, these become the actual programs you run.

### `/internal/` - The brain of our project
This folder contains all the smart logic. Other projects can't use this code (it's private to us).

**`internal/parser/`** - Reads and checks input files
- Takes the text file and turns it into data we can work with
- Makes sure the input makes sense (has start/end rooms, valid numbers, etc.)
- Gives helpful error messages when something is wrong

**`internal/graph/`** - Finds paths through the maze
- Treats rooms and tunnels like a map
- Finds all possible paths from start to end
- Picks the best paths for our ants to use

**`internal/colony/`** - Manages the ant farm
- Keeps track of all rooms, tunnels, and ants
- Knows where each ant is at any moment
- Makes sure ants don't crash into each other

**`internal/solver/`** - The main problem solver
- Takes everything and figures out how to move ants efficiently
- Decides which ant goes where and when
- Makes sure we use the fewest moves possible

**`internal/output/`** - Makes pretty output
- Takes our solution and formats it correctly
- Prints the results exactly how the project wants them

### `/test/` - All our testing stuff
**`test/testdata/`** - Example input files
- `test0.txt`, `test1.txt` - The example files from the project
- `invalid_input.txt` - Files that should cause errors
- `edge_cases.txt` - Tricky situations to test

**`test/integration/`** - Big tests
- Tests that run the whole program start to finish
- Speed tests to make sure our program is fast enough

**`test/examples/`** - Expected answers
- What the output should look like for each test file

### `/pkg/utils/` - Helper functions
Small useful functions that multiple parts of our program might need.

### `/docs/` - Documentation
- `algorithm.md` - Explains how our path-finding works
- `architecture.md` - Explains how all the pieces fit together

## How the pieces work together

1. **Input** → `parser` reads the file and checks if it's valid
2. **Build** → `colony` creates the ant farm with all rooms and tunnels
3. **Solve** → `graph` finds good paths, `solver` figures out ant movements
4. **Output** → `formatter` prints the results

## Why this structure?

**Easy to test**: Each folder has one job, so we can test each part separately.

**Easy to understand**: When you want to change how we read files, you know to look in `parser/`. When you want to change the path-finding, you look in `graph/`.

**Easy to work together**: Different people can work on different folders without stepping on each other's toes.

**Easy to debug**: If something breaks, we can quickly find which part is causing problems.

## Building and running

From the project root:
```bash
# Build the main program
go build ./cmd/lem-in

# Build the visualizer
go build ./cmd/visualizer

# Run tests
go test ./...

# Run the main program
./lem-in test/testdata/test0.txt
```

## Adding new features

- **New input format?** → Add to `parser/`
- **Better path-finding?** → Add to `graph/`
- **New output format?** → Add to `output/`
- **New test cases?** → Add to `test/testdata/`

## Common files you'll work with

- `cmd/lem-in/main.go` - Start here to understand the program flow
- `internal/parser/parser.go` - How we read input files
- `internal/solver/solver.go` - The main algorithm
- `test/testdata/test0.txt` - Simple example to test with

## Tips for new developers

1. Start by reading `cmd/lem-in/main.go` to see the big picture
2. Look at the test files in `test/testdata/` to understand the input format
3. Run the tests to make sure everything works: `go test ./...`
4. Try running the program on the example files to see what it does

Remember: each folder has one main job. If you're confused about where something should go, think about what that code's main purpose is.

---
<p style="text-align:center;color:grey">&copy; claude.ai</p>