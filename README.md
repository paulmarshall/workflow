# workflow

## Introduction
This project is a learning exercise. It is a simple port of aspects in kestra in Go.

## Getting Started
1. Clone repo
2. Run tests `make test`
2. Run CLI app `make go`

## High-Level Design

### Goal
Workflow engine

### Use cases
- Basic (engine)
  - Load flow
  - Execute flow
  - Execute tasks contained in flow
  - Read output from one task and use as input to another
  - Report flow and task status
  - Stop flow
  - Trigger a flow
- Tasks
  - Log message
  - HTTP request
  - Template and return value
  - MQTT publish
- Trigger
  - Schedule (CRON)
  - MQTT subscribe

### Design
Decoupled into various bounded contexts:
- scheduler
  - Starts flow execution based on flow triggers 
  - Communicates with other services via the Queue
- executor
  - Determines next task to execute
  - Updates flow and task status based on events
  - Communicates with other services via the Queue
- worker
  - Responsible for executing tasks in response to events in the Queue
  - Communicates with other services via the Queue
- engine
  - Handles requests from the user
  - Communicates with other services via the Queue

Clients include:
- web
  - visualisation of engine state to authenticated users
  - uses api to manage and report on flow execution
- api
  - control plane for the engine
- cli
  - allows flows to be easily loaded on command line

Entry point is the "server". This can run in several modes:
- `server standalone` = runs all the key services
- `server <service>` = runs a specific service
- `server standalone <flow>` = run all the key services and automatically loads the specified flow file

   
