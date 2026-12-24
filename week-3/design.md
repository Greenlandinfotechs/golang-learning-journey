# TODO App — Algorithm Documentation

**Project:** TODO App (In-Memory)  
**Author:** Emmanuel Ayodele  
**Purpose:** This document describes the algorithm behind every file in the TODO app.  
It is meant to be read alongside the source code during code review.

---

## Table of Contents

1. [task.go — Data Model & Custom Types](#1-taskgo--data-model--custom-types)
2. [store_interface.go — The TaskStore Interface](#2-store_interfacego--the-taskstore-interface)
3. [memory_store.go — In-Memory Implementation](#3-memory_storego--in-memory-implementation)
4. [printer.go — Display Helpers](#4-printergo--display-helpers)
5. [main.go — CLI Command Loop](#5-maingo--cli-command-loop)
6. [todo_test.go — Core Logic Tests](#6-todo_testgo--core-logic-tests)
7. [printer_test.go — Display Tests](#7-printer_testgo--display-tests)

---

## 1. `task.go` — Data Model & Custom Types

### Purpose
Defines the core data structure (`Task`) and the custom types used throughout the app.
This file has no logic — it only describes what a task *is*.

### Algorithm

```
DEFINE custom type TaskID as int
    → Prevents plain integers from being used where a TaskID is expected

DEFINE custom type Priority as string
DEFINE constants:
    PriorityLow    = "Low"
    PriorityMedium = "Medium"
    PriorityHigh   = "High"

DEFINE struct Task:
    ID          TaskID      → unique identifier (auto-assigned by store)
    Title       string      → short description of the task
    Description string      → optional longer detail
    Completed   bool        → false = pending, true = done
    Priority    Priority    → one of Low / Medium / High
    CreatedAt   time.Time   → timestamp when task was created
    UpdatedAt   time.Time   → timestamp of the last edit

DEFINE method StatusLabel on Task:
    IF task.Completed == true:
        RETURN "✅ Done"
    ELSE:
        RETURN "⬜ Pending"
```

### Pseudocode

```
type TaskID     int
type Priority   string

const Low    = "Low"
const Medium = "Medium"
const High   = "High"

struct Task {
    ID, Title, Description, Completed, Priority, CreatedAt, UpdatedAt
}

METHOD Task.StatusLabel() → string:
    if Completed → return "✅ Done"
    else         → return "⬜ Pending"
```

---

## 2. `store_interface.go` — The TaskStore Interface

### Purpose
Defines the **contract** (interface) that any TODO storage system must fulfil.
The rest of the app only depends on this interface — not on how storage works internally.
This means we can swap `MemoryStore` for a database store without changing `main.go`.

### Algorithm

```
DEFINE interface TaskStore:

    Add(title, description, priority) → Task
        → Creates a new task and returns it with its assigned ID

    List() → []Task
        → Returns all tasks currently in the store

    Complete(id TaskID) → error
        → Marks the task with the given ID as done
        → Returns an error if the ID does not exist

    Delete(id TaskID) → error
        → Removes the task with the given ID
        → Returns an error if the ID does not exist

    Edit(id TaskID, title, description, priority) → error
        → Updates an existing task's fields
        → Returns an error if the ID does not exist

    GetByID(id TaskID) → (Task, bool)
        → Returns the task and true  if found
        → Returns empty Task and false if not found
```

### Pseudocode

```
interface TaskStore {
    Add(title, desc, priority)          → Task
    List()                              → []Task
    Complete(id)                        → error
    Delete(id)                          → error
    Edit(id, title, desc, priority)     → error
    GetByID(id)                         → (Task, bool)
}
```

---

## 3. `memory_store.go` — In-Memory Implementation

### Purpose
Implements every method declared in `TaskStore`.
All data is stored in a Go **slice** (composite type) — no database, no file.
A pointer receiver `*MemoryStore` is used throughout so mutations persist on the
original struct rather than a copy.

---

### Algorithm: `NewMemoryStore`

```
FUNCTION NewMemoryStore() → *MemoryStore:
    CREATE a new MemoryStore with:
        tasks  = empty slice of Task
        nextID = 1
    RETURN pointer to the new store
```

---

### Algorithm: `Add`

```
FUNCTION Add(title, description, priority) → Task:

    Step 1: Build a new Task struct:
        ID          = store.nextID
        Title       = title
        Description = description
        Completed   = false          (all new tasks start as pending)
        Priority    = priority
        CreatedAt   = current time
        UpdatedAt   = current time

    Step 2: Append the new task to the store's internal slice

    Step 3: Increment store.nextID by 1
            (so the next call to Add gets a unique ID)

    Step 4: Return the newly created task
```

---

### Algorithm: `List`

```
FUNCTION List() → []Task:

    Step 1: Create a new slice of the same length as store.tasks

    Step 2: Copy all tasks from store.tasks into the new slice
            (a copy prevents callers from mutating internal data)

    Step 3: Return the copy
```

---

### Algorithm: `Complete`

```
FUNCTION Complete(id) → error:

    Step 1: Loop through each task in store.tasks:
        IF task.ID == id:
            SET task.Completed = true
            SET task.UpdatedAt = current time
            RETURN nil   (success — no error)

    Step 2: If the loop finishes without finding the ID:
        RETURN error "task <id> not found"
```

---

### Algorithm: `Delete`

```
FUNCTION Delete(id) → error:

    Step 1: Loop through each task in store.tasks:
        IF task.ID == id:
            Remove it by re-slicing:
                new slice = tasks[0 .. i-1] + tasks[i+1 .. end]
            RETURN nil   (success)

    Step 2: If the loop finishes without finding the ID:
        RETURN error "task <id> not found"
```

---

### Algorithm: `Edit`

```
FUNCTION Edit(id, title, description, priority) → error:

    Step 1: Loop through each task in store.tasks:
        IF task.ID == id:
            SET task.Title       = title
            SET task.Description = description
            SET task.Priority    = priority
            SET task.UpdatedAt   = current time
            RETURN nil   (success)

    Step 2: If the loop finishes without finding the ID:
        RETURN error "task <id> not found"
```

---

### Algorithm: `GetByID`

```
FUNCTION GetByID(id) → (Task, bool):

    Step 1: Loop through each task in store.tasks:
        IF task.ID == id:
            RETURN (task, true)

    Step 2: Task was not found:
        RETURN (empty Task, false)
```

---

## 4. `printer.go` — Display Helpers

### Purpose
Contains all terminal output logic — separated from business logic so `main.go`
stays focused on control flow and these functions can be reused or updated in one place.

---

### Algorithm: `printTask`

```
FUNCTION printTask(task Task):

    Step 1: Print a formatted line containing:
        - task.ID
        - task.Title  (padded to 25 chars for alignment)
        - task.StatusLabel()   (calls the Task method → "✅ Done" or "⬜ Pending")
        - task.Priority
        - task.CreatedAt  (formatted as "02 Jan 2006 15:04")

    Step 2: IF task.Description is not empty:
        Print a second indented line with the description prefixed by 📝
```

---

### Algorithm: `printAllTasks`

```
FUNCTION printAllTasks(tasks []Task):

    Step 1: Print a section header

    Step 2: IF tasks slice is empty:
        Print "No tasks yet" message
        RETURN early

    Step 3: Count pending and done tasks:
        pending = 0, done = 0
        FOR each task in tasks:
            IF task.Completed == true → done++
            ELSE                      → pending++

    Step 4: FOR each task in tasks:
        CALL printTask(task)

    Step 5: Print summary footer:
        "Total: X | Pending: Y | Done: Z"
```

---

### Algorithm: `printHelp`

```
FUNCTION printHelp():
    Print a formatted box listing all available commands:
        add, list, complete, delete, edit, help, quit
```

---

## 5. `main.go` — CLI Command Loop

### Purpose
The entry point of the application. Creates the store, seeds demo tasks,
then runs an infinite loop reading commands from the user until they quit.

### Algorithm: `main`

```
FUNCTION main():

    Step 1: Create store
        DECLARE store as TaskStore interface
        ASSIGN store = NewMemoryStore()
        (using the interface type — main never sees MemoryStore directly)

    Step 2: Seed three demo tasks using store.Add(...)

    Step 3: Print welcome banner and help menu

    Step 4: Create a bufio.Scanner to read lines from os.Stdin

    Step 5: BEGIN infinite loop:

        Print prompt "todo> "
        Read a line from scanner
        Trim whitespace and convert to lowercase → command

        SWITCH command:

            CASE "add":
                Prompt for title
                IF title is empty → print error, continue loop
                Prompt for description (optional)
                Call choosePriority() to get priority selection
                Call store.Add(title, description, priority)
                Print confirmation with new task ID

            CASE "list":
                Call store.List()
                Call printAllTasks() with the result

            CASE "complete":
                Call promptID() to get a task ID
                IF invalid input → continue loop
                Call store.Complete(id)
                IF error → print error message
                ELSE     → print success message

            CASE "delete":
                Call promptID() to get a task ID
                IF invalid input → continue loop
                Call store.Delete(id)
                IF error → print error message
                ELSE     → print success message

            CASE "edit":
                Call promptID() to get a task ID
                IF invalid input → continue loop
                Call store.GetByID(id) → show current title
                Prompt for new title
                IF title is empty → print error, continue loop
                Prompt for new description (optional)
                Call choosePriority() for new priority
                Call store.Edit(id, title, description, priority)
                IF error → print error message
                ELSE     → print success message

            CASE "help":
                Call printHelp()

            CASE "quit" / "exit" / "q":
                Print goodbye message
                Call os.Exit(0)

            DEFAULT:
                IF command is not empty:
                    Print "unknown command" message
```

---

### Algorithm: `prompt`

```
FUNCTION prompt(scanner, label) → string:
    Print label to screen
    Read one line from scanner
    RETURN the trimmed line
```

---

### Algorithm: `promptID`

```
FUNCTION promptID(scanner, label) → (TaskID, bool):
    raw = prompt(scanner, label)
    n   = convert raw to integer

    IF conversion failed OR n < 1:
        Print "enter a valid ID" error
        RETURN (0, false)

    RETURN (TaskID(n), true)
```

---

### Algorithm: `choosePriority`

```
FUNCTION choosePriority(scanner) → Priority:
    Print priority menu: [1] Low  [2] Medium  [3] High

    Read user input:
        CASE "1" → RETURN PriorityLow
        CASE "3" → RETURN PriorityHigh
        DEFAULT  → RETURN PriorityMedium   (covers "2", blank, invalid)
```

---

## 6. `todo_test.go` — Core Logic Tests

### Purpose
Tests every method on `MemoryStore` using Go's table-driven test pattern.
Each test function isolates one behaviour, making failures easy to diagnose.

### Testing Strategy

```
FOR each core function, test THREE scenarios:
    1. Happy path   — correct input, expected output
    2. Edge case    — boundary conditions (empty store, zero ID)
    3. Error path   — invalid input, missing ID, expected error returned
```

### Test Inventory

```
TestAdd
    ├─ first task    → ID = 1, title stored, Completed = false, CreatedAt set
    ├─ second task   → ID = 2 (auto-increment works)
    └─ third task    → priority stored correctly

TestList
    ├─ empty store   → returns empty slice (not nil)
    ├─ seeded store  → returns all 3 tasks
    └─ copy safety   → mutating returned slice does NOT affect store

TestComplete
    ├─ valid ID      → task.Completed = true, UpdatedAt refreshed
    └─ invalid ID    → error returned

TestDelete
    ├─ valid ID      → store length decreases by 1
    ├─ invalid ID    → error returned
    └─ integrity     → remaining tasks are untouched after delete

TestEdit
    ├─ valid ID      → title, description, priority all updated
    └─ invalid ID    → error returned

TestGetByID
    ├─ existing ID 1  → (task, true)
    ├─ existing ID 3  → (task, true)
    ├─ missing ID 999 → (zero Task, false)
    └─ missing ID 0   → (zero Task, false)

TestStatusLabel
    ├─ Completed = false → "⬜ Pending"
    └─ Completed = true  → "✅ Done"

TestMemoryStoreImplementsInterface
    └─ compile-time check: *MemoryStore must satisfy TaskStore

TestFullWorkflow  (integration test)
    Step 1: Add two tasks → verify count = 2
    Step 2: Complete task 1 → verify Completed = true
    Step 3: Edit task 2 → verify updated fields
    Step 4: Delete task 1 → verify count = 1
    Step 5: GetByID(task1) → verify not found
```

---

## 7. `printer_test.go` — Display Tests

### Purpose
Tests all printer/display functions by capturing what they write to `stdout`
and asserting the output contains expected strings.

### Key Technique: `captureOutput`

```
FUNCTION captureOutput(fn) → string:

    Step 1: Save the current os.Stdout to a variable

    Step 2: Create an OS pipe (reader, writer)
            Redirect os.Stdout to the writer end of the pipe

    Step 3: Execute fn()
            (all fmt.Print/Println calls inside fn write to the pipe)

    Step 4: Close the writer
            Restore os.Stdout to the saved original

    Step 5: Read all bytes from the reader end of the pipe
            RETURN as a string
```

### Test Inventory

```
TestPrintTask
    └─ output contains: task ID, title, priority, "⬜ Pending", description

TestPrintTask_NoDescription
    ├─ completed task shows "✅ Done"
    └─ description line (📝) NOT printed when description is empty

TestPrintAllTasks_Empty
    └─ output contains "No tasks" message

TestPrintAllTasks_WithTasks
    └─ output contains: task titles, "Pending: 1", "Done: 1", "Total: 2"

TestPrintHelp
    └─ output contains all 7 commands: add, list, complete, delete, edit, help, quit

TestChoosePriority
    ├─ input "1" → PriorityLow
    ├─ input "2" → PriorityMedium
    ├─ input "3" → PriorityHigh
    ├─ blank     → PriorityMedium  (default)
    └─ invalid   → PriorityMedium  (default)
```

---

## How to Run

```bash
# Run the app interactively
go run main.go

# Run all tests with coverage report
go test -v -cover

# See coverage broken down per function
go test -coverprofile=coverage.out
go tool cover -func=coverage.out
```

---

## Coverage Summary

| File | Functions | Coverage |
|---|---|---|
| `memory_store.go` | NewMemoryStore, Add, List, Complete, Delete, Edit, GetByID | **100%** |
| `task.go` | StatusLabel | **100%** |
| `printer.go` | printTask, printAllTasks, printHelp | **100%** |
| `main.go` | main, prompt, promptID, choosePriority | 0% (interactive I/O — not unit-testable) |

> Interactive I/O functions in `main.go` cannot be unit-tested without a running terminal.
> This is normal and expected for CLI entry points in Go.
