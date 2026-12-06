# Fabwright

This repository uses the Fabwright plugin (`fabwright`). These rules apply in every session.

- Development requests run through `/fabwright:start <request>`. The user types it; do not start a workflow on your own initiative.
- `/fabwright:resume [ID]` continues a paused or interrupted workflow, and `/fabwright:status` lists them. A session-start notice may list such workflows. Mention them, but resume only when the user asks. The exception is a notice after compaction: if you were orchestrating that workflow in this conversation, carry on.
- Workflow state lives in `.fabwright/workflows/<id>/manifest.json` and is changed **only** through `fabwright-state` commands. Never edit a manifest directly.
- `.fabwright/config.json` holds this repository's Fabwright settings (validation commands, review policy, hooks, protected paths). Check it with `fabwright-state config`.
- While a workflow is active, the Fabwright andon denies `git push`, deployments, destructive commands, protected paths and manifest edits. A denial that starts with "Fabwright andon" is final: do not work around it. Report it and ask the user.
