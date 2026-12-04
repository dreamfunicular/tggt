tggt - an operating system for your workflow

How have we as a species fucked up so thoroughly that the silicon wings with which we have tamed the skies have made it harder than ever to keep our eyes on the prize?
The answer, of course, is in programs and profits.
Your computer is a divine machine endowed with a power of which our ancestors can only dream. That same divinity is also host to a wide range of parisites; not computer viruses or data harvesters but *attention* viruses who convert your time on this Earth into views, likes, clicks, and surveillance reports. 
This is the inevitable working of a capitalist-occupied hinterland, computing, whose only regulations serve to enrich the creatures that emerge from the Bay, at the expense of you and yours.
There is a hidden province, though, in which the forces of darkness cannot reach us with their tendrils that extract from our bloodstream and all the time and training data in the world.
That refuge is the terminal, where the user reigns supreme. A halcyon place where text is piped between good ol' programs, where config files, not ad profiles dictate the lay of the land.
To those who doubt that the terminal can really support a 21st century workflow, I invite you to try. Today's terminal is a powerful place of sovereignty, and a place that can meaningfully support a wide variety of jobs. Even if you need to leave the safety for some things, it's always a gentle home to return to. For evidence of the terminal's efficacy, look to this program--it itself was built entirely in the terminal, without LLMs. At one point, every program was built in the terminal, and yet we still reached this moment.
So, take this as an invitation to liberation. Come run away with me to the land of focus and freedom. Come to the terminal, with a workflow enabled by tggt.

tggt is a modular productivity suite designed to enable terminal-based workflows. It provides a task management system built around time blocking and the Pomodoro Technique, whose name I cringe when I say it.
The software provides a powerful system of hooks that users can use to infinitely extend its task management functionality. software, as God intended.
Tggt is configured with a set of defaults, which can be modified in ~/.tggt/config.json. Hooks can be added to ~/.tggt/hooks.json.

# Modules
## Task management system
Task management provides the user with a user-readable todo.md file that they can manipulate using a straightforward system of commands.
The top task in todo.md is the active task. The active task is displayed to the user via tmux and/or the desktop environment.
Tasks are organized in todo.md by their prioritization.

tggt list - displays the tasks in todo
tggt add <number> <task> - adds a task to todo.md. Priority defaults to 0 (highest)
task rm <number> - removes a task from todo.md
tggt done - moves the top task of todo.md into done.md
tggt change <old> <new> - changes a task's priority from the old value to the new

For MVP, the task tracking system will use Unix coreutils to accomplish basic operations on a .md file.
After MVP, the task tracking system will use its own Go implementations that interface with a todo.json file shadowing todo.md and provide richer support for hooks.

## Work/break timer system
The timer system sets timers for work periods and break periods, with durations defined by the user in config.json.
The timer system automatically times how much work was dedicated to each task, logging it appropriately to todo.md.
The timer system enables extensibility through powerful hooks.

## Hooks system
Hooks, defined in hooks.json, allow the user to configure different built-in and plugged-in modules to be executed automatically when a condition is met.
For example, the user can set for a game or messaging app to open automatically at the completion of a work timer
Upon the completion of a timer or task, and on shell startup, the condition of every hook in hooks.json is checked in the configured order. If a hook's condition is satisfied, the hook's function is executed.

A hook has the following attributes:
0. uuid
1. name
2. condition, which is checked at every hookCheck
3. function, which is called at hookCheck if the associated condition is met
A condition has the following attributes:
0. uuid
1. mode ("daily", "timeless", "taskEnd", "taskStart")
2. resetTime
3. cyclesThreshold

Conditions are processed differently depending on the mode:
*Daily* hooks are executed the first time each day that at least cyclesThreshold cycles have elapsed since resetTime. This could be used as a morning routine, for example.
*Timeless* hooks are executed every time cyclesThreshold cycles have elapsed since the hook was last run. This could be used to fetch news updates every other work timer, for example.
*taskStart* and *taskEnd* hooks are executed only when a task is started, or completed, respectively. This could be used to download information about a bug ticket, for example.

# Development Practices
I developed this software without using any LLMs or even IDEs. I did this to ensure the quality of the code, to grow my knowledge of the craft, and most importantly, because it's fun.
