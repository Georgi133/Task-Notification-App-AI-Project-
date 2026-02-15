# Copilot Instructions – Task Notifier (Windows Desktop App)

## Project Overview

Task Notifier is a lightweight Windows desktop application built using Go and the Fyne GUI toolkit.  
The application allows users to create time-based tasks and receive notifications when a task reaches its scheduled execution time.

The application is designed to:

- Run automatically when Windows loads.
- Operate in the background while monitoring upcoming tasks.
- Store all persistent data locally using SQLite.
- Provide a clean, single-page user interface.
- Follow professional project structure and naming conventions.

This is a production-style desktop application and should follow best practices for Go, Fyne, and SQLite usage.

---

## Core Concept

Each task contains:

- Name (required)
- Execution date and time (required)
- Status (default: upcoming)

The status is managed internally and should not be exposed during task creation.

The application monitors all upcoming tasks in the background and triggers a desktop notification when their execution time is reached.

---

## Interface Philosophy

The application is single-page oriented.

There is one primary window containing a small embedded dynamic section that can switch between:

- Upcoming tasks (default view)
- Resolved tasks
- New task creation form

Upcoming tasks must provide a resolve action beside each entry.  
Resolved tasks must provide a delete action beside each entry.

When a task reaches its execution time:

- A notification popup must appear.
- A desktop sound should play.
- The popup must include:
  - Close button ("X" at the top right)
  - Resolve action
  - Reschedule option with editable time field

If the popup is manually closed using the "X", the task should be resolved automatically.

While a popup is active, no duplicate notifications should occur for the same task.

---

## Architecture & Engineering Expectations

The agent must:

- Follow idiomatic Go project structure.
- Separate concerns properly (UI, business logic, persistence, scheduling).
- Use clean folder organization.
- Use meaningful, professional file and package names.
- Avoid monolithic files.
- Keep logic modular and testable where possible.

All naming (files, folders, functions, variables, packages) must follow Go best practices and conventional formatting.

The project structure should be scalable and maintainable, even though the app is small.

---

## Persistence

- SQLite must be used as the storage engine.
- The database must be embedded/local.
- All task records must be persisted reliably.
- The data layer must be separated from UI logic.

The database file should be stored in a proper OS-specific user configuration directory.

---

## Background Processing

The application must:

- Continue running in the background.
- Monitor execution times efficiently.
- Avoid unnecessary CPU usage.
- Ensure time-based checks are reliable and accurate.

Concurrency must follow Go best practices.

---

## Code Quality Requirements

The agent must:

- Follow clean architecture principles where reasonable.
- Avoid hardcoding values.
- Use constants where appropriate.
- Keep UI logic separate from scheduling and database logic.
- Use proper error handling.
- Avoid global state unless justified.
- Write readable, maintainable code.

All implementation decisions must reflect professional Go development standards.

---

## Deployment Intent

The final application should:

- Build into a standalone Windows executable.
- Require no external runtime installation.
- Be production-ready in structure and organization.

---

This document provides context and development guidance.  
The agent should interpret and implement using professional judgment aligned with Go, Fyne, and SQLite best practices.
