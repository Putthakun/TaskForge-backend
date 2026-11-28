# TaskForge — Project Blueprint

**Document Version:** 1.0  
**Project Type:** Backend Engineering  
**Language:** Go  
**Owner:** Project Developer  
**Development Approach:** Incremental Development  
**Architecture Strategy:** Start Simple, Evolve Gradually

---

## 1. Project Overview

TaskForge is a background job processing platform.

The system allows clients to submit background jobs, store them persistently, execute them through workers, and retrieve their execution status.

### Product Vision

Build a reliable, maintainable, and scalable background job processing system while evolving its architecture incrementally.

### Engineering Goals

- Develop strong Go backend engineering skills.
- Understand database design and transactions.
- Learn concurrency and synchronization.
- Understand job processing and distributed systems.
- Practice software architecture and engineering trade-offs.
- Build production-quality software incrementally.

---

## 2. Core Development Principles

1. Start with the smallest functional system.
2. Build a modular monolith first.
3. Do not introduce unnecessary infrastructure.
4. Do not implement future-stage features prematurely.
5. Prioritize correctness and maintainability over complexity.
6. Every feature must have clear requirements and acceptance criteria.
7. Every milestone must include automated tests.
8. Document important architectural decisions.
9. Expand scope only after reviewing the current implementation.
10. The project owner must approve significant scope changes.

---

## 3. Technology Strategy

### Initial Technology Stack

| Component | Technology |
|---|---|
| Language | Go |
| HTTP Framework | Gin |
| Database | PostgreSQL |
| Database Driver | pgx |
| SQL Generation | sqlc (optional after evaluation) |
| Migration | golang-migrate |
| Testing | Go Testing |
| Containerization | Docker |
| API Documentation | OpenAPI |

### Deferred Technologies

Do not introduce these technologies during Stage 1:

- Redis
- RabbitMQ
- Kafka
- Kubernetes
- Microservices
- Distributed Tracing
- Complex Authentication Systems

These technologies may be introduced in future stages when justified by actual requirements.

---

## 4. System Evolution Roadmap

### Stage 1 — Basic Job Processor (MVP)

**Objective:** Build a functional background job processing system.

Scope:

- Create Job API.
- Retrieve Job by ID.
- List Jobs.
- Persist Jobs in PostgreSQL.
- Define Job Status.
- Implement a basic Worker.
- Execute registered Job Handlers.
- Update Job Status after execution.
- Basic error handling.
- Unit and integration tests.
- Docker Compose for local development.

Initial Job Status:

- PENDING
- RUNNING
- SUCCEEDED
- FAILED

Initial Job Types:

- Generate Report
- Process Data

Constraints:

- Single application deployment.
- One worker process.
- No multi-tenancy.
- No authentication.
- No distributed processing.
- No automatic retry.
- No scheduled jobs.

**Acceptance Criteria:**

- Client can create a Job.
- Job is persisted in PostgreSQL.
- Worker can retrieve and execute Jobs.
- Job status is updated correctly.
- Client can retrieve Job status.
- Restarting the application does not delete persisted Jobs.
- Automated tests pass.

**Exit Condition:** A complete end-to-end Job Processing workflow works reliably in a local environment.

---

### Stage 2 — Reliable Job Processing

**Objective:** Improve execution reliability and support multiple workers.

Scope:

- Multiple Worker Instances.
- Concurrent Job Execution.
- Atomic Job Claiming.
- Database Locking.
- Worker Heartbeat.
- Job Lease.
- Crash Recovery.
- Graceful Shutdown.
- Concurrency Tests.

Engineering Topics:

- PostgreSQL SELECT FOR UPDATE SKIP LOCKED.
- Database Transactions.
- Race Conditions.
- Mutex and Channels.
- Context Cancellation.
- Worker Coordination.

**Acceptance Criteria:**

- Multiple workers can execute different jobs concurrently.
- The same job cannot be claimed by two valid workers simultaneously.
- Crashed workers do not permanently block jobs.
- Expired leases can be recovered safely.

---

### Stage 3 — Advanced Job Management

**Objective:** Add advanced execution controls.

Scope:

- Automatic Retry.
- Exponential Backoff.
- Maximum Attempts.
- Execution Timeout.
- Job Priority.
- Delayed Jobs.
- Scheduled Jobs.
- Dead Letter Handling.
- Idempotency.

**Acceptance Criteria:**

- Failed jobs can be retried according to policy.
- Jobs cannot retry indefinitely.
- Timed-out executions are handled.
- Duplicate submissions are controlled.
- Priority and scheduling behavior are tested.

---

### Stage 4 — Multi-tenant Platform

**Objective:** Allow multiple clients to use the platform securely.

Scope:

- User Authentication.
- API Key Management.
- Tenant Management.
- Tenant Data Isolation.
- Authorization.
- Rate Limiting.
- Tenant-level Resource Limits.

**Acceptance Criteria:**

- Tenants cannot access other tenants' jobs.
- API keys can be revoked.
- Unauthorized requests are rejected.
- Resource limits are enforced.

---

### Stage 5 — Distributed Processing

**Objective:** Evolve the system into a distributed processing platform.

Scope:

- Separate API and Worker Deployments.
- Message Broker Evaluation.
- RabbitMQ or another suitable broker.
- Event-driven Processing.
- Distributed Worker Coordination.
- Reliable Event Delivery.
- Outbox Pattern.
- Webhook Delivery.
- Horizontal Scaling.

**Acceptance Criteria:**

- API and workers can scale independently.
- Events are not silently lost.
- Worker failures are recoverable.
- Duplicate event delivery is handled safely.

---

### Stage 6 — Production Engineering

**Objective:** Improve operational readiness and system performance.

Scope:

- Structured Logging.
- Prometheus Metrics.
- Grafana Dashboards.
- OpenTelemetry.
- Distributed Tracing.
- Load Testing.
- Performance Optimization.
- CI/CD.
- Security Review.
- Deployment Automation.
- Backup and Recovery.
- Operational Documentation.

**Acceptance Criteria:**

- System behavior can be monitored.
- Performance bottlenecks can be identified.
- Deployment is repeatable.
- Recovery procedures are documented and tested.
- Load test results are recorded.

---

## 5. Stage 1 — Initial API Contract

Base Path: `/api/v1`

| Method | Endpoint | Description |
|---|---|---|
| POST | /jobs | Create a Job |
| GET | /jobs | List Jobs |
| GET | /jobs/:id | Retrieve Job |

### Create Job Example

Request:

```json
{
  "type": "generate_report",
  "payload": {
    "report_id": "report-123",
    "format": "pdf"
  }
}
```

Response:

```json
{
  "id": "job-id",
  "type": "generate_report",
  "status": "PENDING",
  "created_at": "2026-11-28T06:00:00Z"
}
```

The initial API must return after the Job has been successfully persisted.

It must not wait for Job execution to finish.

---

## 6. Stage 1 — Initial Architecture

Architecture: Modular Monolith

Components:

1. HTTP API
2. Job Service
3. Job Repository
4. Worker
5. Job Handler Registry
6. PostgreSQL

All components initially run within one application deployment.

Keep business logic independent from HTTP handlers and database implementation.

---

## 7. AI Agent Instructions

When working on this project, AI agents must follow these rules:

### Before Implementation

1. Read this entire Project Blueprint.
2. Identify the current development stage.
3. Read existing project documentation.
4. Inspect the existing codebase before proposing modifications.
5. Understand existing architectural decisions.
6. Confirm the requested task belongs to the current scope.

### During Implementation

1. Follow existing Go conventions.
2. Keep code simple and maintainable.
3. Avoid unnecessary abstractions.
4. Separate business logic from infrastructure.
5. Handle errors explicitly.
6. Use context.Context appropriately.
7. Write tests for new functionality.
8. Never silently change API contracts.
9. Never introduce new infrastructure without approval.

### After Implementation

Provide:

- Summary of changes.
- Files created or modified.
- Architectural decisions.
- Tests performed.
- Test results.
- Known limitations.
- Suggested next steps.

### Scope Protection

If a requested feature belongs to a future stage:

- Explain which stage it belongs to.
- Explain why it is not included in the current scope.
- Do not implement it automatically.
- Ask for project owner approval before expanding scope.

### Architecture Changes

Important architecture changes must be documented as ADRs.

Format:

- Decision Title
- Context
- Options Considered
- Decision
- Consequences
- Status

---

## 8. Project Documentation Structure

Maintain the following documentation:

```text
taskforge/
├── docs/
│   ├── PROJECT_BLUEPRINT.md
│   ├── REQUIREMENTS.md
│   ├── API_SPECIFICATION.md
│   ├── ARCHITECTURE.md
│   ├── DATABASE_DESIGN.md
│   ├── DEVELOPMENT_PLAN.md
│   ├── TESTING_STRATEGY.md
│   └── adr/
│       └── 0001-initial-architecture.md
├── cmd/
├── internal/
├── migrations/
├── tests/
├── deployments/
├── scripts/
├── Dockerfile
├── docker-compose.yml
├── Makefile
└── README.md
```

Documentation must be updated whenever an approved architectural or requirement change occurs.

---

## 9. Current Project Status

**Current Stage:** Stage 1 — Basic Job Processor

**Current Milestone:** Requirement and System Design

**Implementation Status:** Not Started

**Next Tasks:**

1. Finalize Stage 1 requirements.
2. Design initial database schema.
3. Create ERD.
4. Finalize Job State Machine.
5. Finalize API specification.
6. Review architecture.
7. Approve Stage 1 design.
8. Begin implementation.

---

## 10. Definition of Project Success

TaskForge is successful when the developer can independently explain and implement:

- Go backend architecture.
- Database design.
- Transaction management.
- Concurrent job execution.
- Worker coordination.
- Failure recovery.
- Distributed processing.
- System observability.
- Engineering trade-offs.

The goal is not to build the most complex system.

The goal is to build a simple system correctly, understand its limitations, and evolve it into a more sophisticated system through justified engineering decisions.
