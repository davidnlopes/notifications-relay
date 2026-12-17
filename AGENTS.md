# notifications-relay

## Foundations

Every change follows these two documents. Read them before you plan or execute any work.

@CONTRIBUTING.md
@QUALITY.md

### Documentation

- Never create documentation on your own initiative. When lasting knowledge has no home, propose where it would live and what it would say, and create it only once the user agrees.
- AGENTS.md, QUALITY.md, and CONTRIBUTING.md set the direction for every change. Watch for prose in them that is stale or wrong, and propose the exact edit to the user, but never change these documents without the user's explicit approval.

## This project

### Mental model

notifications-relay receives webhooks from sources, matches each event against the configured routes, and posts it to the sinks those routes name. It stores nothing. [README.md](README.md) documents the configuration, the events and their attributes, the HTTP API, and how to add a source or sink.
