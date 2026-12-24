<!-- TODO App Sketch

    Stept 1. Create a Task Structure
        Create a struct named Task
        The struct should contain:
            ID
            Title
            Completed status
            CreatedAt timestamp

    Step 2. Create a TODO Interface
        Define an interface containing:
            AddTask()
            ListTasks()
            CompleteTask()
            DeleteTask()
            EditTask()

    Step 3. Create a TodoApp Struct
        Store tasks in a slice (array-like structure)
        Keep a counter for task IDs

    Step 4. Add Task Logic
        Increment ID counter
        Create a new task
        Save task into memory

    Step 5. List Task Logic
        Loop through all tasks
        Display task details

    Step 6. Complete Task Logic
        Search task by ID
        Change completed status to true

    Step 7. Delete Task Logic
        Find task by ID
        Remove task from slice

    Step 8. Edit Task Logic
        Find task by ID
        Update the title

    Step 9. Command-Line Handling
        Read command-line arguments
        Match command using switch statement:
            add
            list
            complete
            delete
            edit

    Step 10. Testing
        Write test functions for:
        AddTask
        CompleteTask
        DeleteTask
        EditTask -->