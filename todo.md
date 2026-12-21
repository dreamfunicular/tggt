# 0.1.0 MVP User Stories
MVP is designated as encompassing the core functionality of tggt. At MVP, tggt should be capable enough to be used in its own development process (we call this Recursive Self-Improvement).

tasks: The user can use *tggt list* to see the top five tasks in the queue. DONE
tasks: The user can use *tggt add <task description>* to add a task to the bottom of the queue. DONE
tasks: The user can use *tggt done* to delete the top task in the queue and add it to the archive. DONE
tasks: The user can use *tggt rm <number>* to remove a task from the task queue. DONE
tasks: The user can use *tggt pick <number>* to promote a task from any position in the queue to the active task. DONE
tasks: The user can use *tggt list* to see a pleasantly formatted version of the tasks in queue. DONE
tasks: The user can use *tggt add <incomplete task description>* and be met with an interactive UI to describe the task.

hooks: The user can see the name of the active task in tmux.
hooks: The user can set hooks to recurringly set tasks automatically.
hooks: The user can set hooks to perform tasks when events occur, passing the event information and active task to each hook.

timer: The user can start timers
timer: The user is notified when a timer expires.
timer: When a timer expires, the user is prompted to begin another timer.
timer: The user can trigger hooks with timer expirations and beginnings.

# 0.2.0 User Stories
tasks: The user can add a task which is a child of an existing task
tasks: The user can use *tggt add <number>* to insert a task into the queue at any position.
tasks: The user can use *tggt pick* to promote a task from any position in the queue to any other position in the queue.
tasks: The user can visualize task relationships.

hooks: The user can use tggt hooks in data-secure environments because hooks can be blinded from seeing tasks which have or do not have specified tags.

config: The user is able to configure important user variables in a config file: timer duration, hook visibility behavior, tmux integration, zero vs one indexing, etc.

# 0.3.0 User stories
tasks: The user can edit the tasks.md file and have their per-line edits be preserved, barring changes to the corresponding task json.
sync: The user can sync task information across devices using a server

# 0.4.0 User stories
mcp: The user can interact with tggt's state using AI agents with model context protocol.
