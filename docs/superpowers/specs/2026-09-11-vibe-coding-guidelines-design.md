# Vibe Coding Guidelines Design

> **Status: Draft** — `AGENTS.md` and `docs/vibe-coding/` are not implemented yet.

## Purpose

Create a repository-specific instruction system that helps AI coding agents and
human contributors work safely and consistently in `be-yourmoments-backup`.
The guidance must preserve the repository's existing microservice boundaries,
require evidence before changes, encourage small verified edits, and route work
through appropriate Superpowers skills.

## Scope

The instruction system applies only to `be-yourmoments-backup`. It documents the
five Go services (`photo-svc`, `upload-svc`, `user-svc`, `transaction-svc`, and
`notification-svc`), shared protobuf modules, infrastructure, and CI/CD assets.
It does not modify application behavior, service contracts, dependencies,
deployment configuration, or existing developer changes.

## Structure

The repository will use a hybrid structure:

```text
be-yourmoments-backup/
|-- AGENTS.md
`-- docs/
    `-- vibe-coding/
        |-- README.md
        |-- context.md
        |-- workflow.md
        |-- skills.md
        |-- quality-gates.md
        `-- task-template.md
```

`AGENTS.md` is the concise, automatically discoverable entry point for coding
agents. It defines repository-wide guardrails and directs readers to the detailed
documents. The `docs/vibe-coding` folder is the canonical handbook for both AI
agents and developers.

## Components

### `AGENTS.md`

- Limit instructions to this repository and all directories below it.
- Require reading `context.md` before planning or changing code.
- Require relevant Superpowers skills, beginning with `using-superpowers` and
  then selecting process skills according to the task type.
- Protect secrets, generated files, API contracts, migrations, and unrelated
  working-tree changes.
- Define the minimum completion standard: focused change, formatting, tests,
  static checks where available, and an honest final report.

### `README.md`

- Explain the purpose of the handbook and the recommended reading order.
- Provide a small task-type-to-document navigation table.
- Keep the handbook usable by developers who are not using an AI agent.

### `context.md`

- Describe the product, service map, principal technologies, shared modules,
  communication paths, persistence, and infrastructure.
- Record repository-specific commands and where to verify them.
- State uncertainty explicitly where the codebase must be inspected rather than
  assuming that existing documentation is current.

### `workflow.md`

- Define the lifecycle: orient, clarify, inspect, design, plan, implement,
  verify, review, and report.
- Require small scopes and explicit ownership boundaries.
- Define handling for dirty worktrees and unexpected pre-existing changes.
- Require root-cause analysis before bug fixes and forbid speculative edits.

### `skills.md`

- Map task types to available Superpowers skills.
- Require `brainstorming` for creative or behavioral changes,
  `writing-plans` for approved multi-step work, `systematic-debugging` for bugs
  and failures, `test-driven-development` for features and fixes, and
  `requesting-code-review` before completing substantial work.
- Explain that skill instructions are read from their installed source and must
  not be copied into prompts as stale substitutes.
- Define precedence: explicit user instructions, repository instructions,
  applicable skills, and task-local conventions.

### `quality-gates.md`

- Provide pre-edit, implementation, service-level verification, contract,
  database, security, and completion checks.
- Prefer targeted Go tests first, followed by the affected module's full test
  suite when practical.
- Require `gofmt` for changed Go files and prohibit claims about checks that were
  not run.
- Add special checks for protobuf changes, migrations, Docker/Compose, and
  cross-service behavior.

### `task-template.md`

- Capture goal, scope, affected service, constraints, acceptance criteria,
  required context, risks, verification commands, and out-of-scope items.
- Remain short enough to use at the beginning of ordinary coding sessions.

## Workflow And Information Flow

An agent starts with `AGENTS.md`, loads `context.md`, and then uses the task type
to select the relevant workflow and skill guidance. The task template turns the
user request into explicit scope and acceptance criteria. Implementation follows
the repository's existing service patterns. Verification evidence is checked
against `quality-gates.md`, then summarized to the user with changed files,
checks run, and any remaining risks.

```text
User request
    -> AGENTS.md guardrails
    -> context.md repository model
    -> skills.md task routing
    -> workflow.md execution lifecycle
    -> quality-gates.md verification
    -> concise evidence-based handoff
```

## Safety And Error Handling

- Never print, commit, or modify credentials from `.env` files, service account
  keys, CI secrets, or Kubernetes secrets unless the user explicitly scopes the
  task to secure secret management.
- Preserve unrelated changes in the working tree and stop only when overlapping
  edits make safe progress impossible.
- Treat generated protobuf output, database migrations, public HTTP/gRPC
  contracts, and deployment files as high-impact areas requiring explicit
  verification.
- When a command fails, report the failing command and relevant error, diagnose
  the cause, and avoid claiming completion until the required gate passes or the
  limitation is clearly disclosed.
- Do not run destructive database, Git, filesystem, or deployment commands
  without explicit user authorization and exact target validation.

## Documentation Verification

Because this change is documentation-only, verification will consist of:

1. Confirming all planned files exist and are linked from `AGENTS.md` or the
   handbook `README.md`.
2. Searching for unfinished markers and incomplete sections.
3. Checking Markdown structure and relative links.
4. Comparing documented commands and service names against the current
   repository files.
5. Confirming the diff contains no application, secret, generated, or unrelated
   file changes.

## Acceptance Criteria

- A new contributor can identify the correct service and validation path before
  editing code.
- An AI coding agent is explicitly instructed to use applicable Superpowers
  skills and follow their gates.
- Repository context is centralized in `context.md` without presenting uncertain
  details as facts.
- Safety rules cover secrets, dirty worktrees, generated code, migrations,
  contracts, and destructive commands.
- Every handbook document is reachable from a clear entry point.
- The guidance remains specific to `be-yourmoments-backup` and does not affect
  sibling repositories.
