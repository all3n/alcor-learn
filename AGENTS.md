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
