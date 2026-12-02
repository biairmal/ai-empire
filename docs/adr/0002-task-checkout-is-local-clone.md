# Task checkout is a local clone of the mirror, not a git worktree

The machine agent keeps one bare mirror per repository. A `git worktree` would be the obvious per-task checkout, but its `.git` file points at a host path that does not exist inside the container, so git breaks there. Each task checkout is therefore `git clone --local` from the mirror, which hardlinks objects and stays cheap. Do not "simplify" this back to worktrees.
