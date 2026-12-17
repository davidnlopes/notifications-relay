# Contributing

This document describes how a change is proposed, built and merged, for people and agents alike.
[QUALITY.md](QUALITY.md) completes it: it lists the gates a change must pass before it merges.

## Pass every quality gate

Every gate in [QUALITY.md](QUALITY.md) blocks the merge.
Run the deterministic gates before you open the pull request.
Judgment gates have no command: check the ones that apply yourself, and say in the description how the change meets each of them.

## Documentation

1. **Code comments are for tools, never for people or agents.** A comment may stay only if a tool wrote it or a tool reads it, so that deleting it would change what some tool does. A tool that only renders a comment as documentation for people does not count. Anything written for a human or AI agent goes elsewhere: the code should say what it does, and the reasoning behind it belongs in the commit and the pull request, where it stays tied to the change that needed it.
2. **Documents describe the present, not the past.** A reader must not be able to tell what changed or when. When a change makes a document false, rewrite the affected text in the same pull request so it states only what is true now. Git history is the record of how the project got here.

## Tooling

The project's automation, such as a Taskfile, a Makefile or a scripts folder, is the interface to the project for people, agents and CI alike.
Its targets carry the right versions, flags, credentials and order, so the same operation behaves the same whoever runs it.

- Use a target whenever one exists, instead of running the underlying tool by hand. List the targets with the runner itself rather than guessing them.
- When an operation that others will repeat has no target, add one rather than documenting a raw command, so the next contributor and CI run it exactly the same way.
- When a target is broken or does not fit, fix the target rather than working around it.
