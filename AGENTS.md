# Repository Instructions

## Spec-driven task workflow

For every feature, refactor, architecture change, integration, or other implementation task, follow the workflow in `specs/README.md`.

Before changing implementation files:

1. Create or select one task directory under `specs/tasks/`.
2. Clarify material ambiguities with the user and record the resolved details in Markdown.
3. Complete the task requirements, design, and implementation plan, including the exact file-change scope and validation steps.
4. Present the concrete plan and wait for the user's explicit agreement.

After agreement, treat the approved plan as authorization to execute continuously through implementation, testing, documentation updates, and final reporting. Continue autonomously until the agreed task is complete. Return to the user for another decision only when the required scope materially changes, a destructive or external high-risk action was not covered by the agreement, or progress requires a business choice that cannot be inferred safely.

Keep the task Markdown synchronized with actual progress and evidence. Completion requires both the implementation and the agreed verification to be finished.

Each approved plan must define commit checkpoints. At every completed checkpoint, run its scoped validation, update the task Markdown, review the exact staged diff, and create a focused local commit before starting the next checkpoint. Preserve unrelated user changes and exclude them from the commit. A commit does not authorize push, deployment, tagging, or release.

## Local changes take effect after commits

The repo owner's standing instruction is that committed local changes must go live locally right away. After every commit that changes server, web, or build code on this machine, run the following without asking again; docs-only commits do not need it:

```bash
./manager local restart            # rebuild, then restart
./manager local restart --no-build # restart only, after config-only changes
```

Keep the address, database, secrets, and log file as configured in `data/local-instance.env` (untracked); never print or commit its values. If the rebuild or restart fails, say so explicitly instead of leaving the previous build running unnoticed. Restarting this local instance is not a deployment.

Development commands are `./manager <command>`; there is no Makefile. Run `./manager help` for the full list, and use the matching commands (`./manager test`, `./manager lint`, `./manager vulncheck`, `./manager check`, `./manager build`) as checkpoint validation.
