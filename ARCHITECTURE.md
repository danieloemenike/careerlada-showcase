# How CareerLada is put together

## The parts

| Part | Job |
| --- | --- |
| **Website** | Public pages, the member dashboard and the courses. Runs on Cloudflare's edge network. |
| **Admin app** | A separate application for staff. It has no public access. |
| **API** | One Go service that owns the business rules and is the only writer to the main database. |
| **Background work** | Crawling, link checks, AI runs, notifications and clean-up, driven by queues and schedules. |
| **CV parser** | A small Python service that turns Word and PDF files into structured text. |
| **Realtime gateway** | Holds the WebSocket connections for messages and presence. |

## Decisions that shaped it

### Three layers, one direction
HTTP handlers call services, and services call repositories. Lower layers never import higher ones, and business rules never live in a handler or a page. That lets most rules be tested without a server.

### Contracts are written once
Data that crosses between Go, TypeScript and Python is defined in shared contracts and checked on both sides. A change that breaks a consumer fails a test, not a visitor.

### Save first, publish second
Messages and notifications are written to the database in the same step as the change that caused them, then published by a separate relay. If the queue is down, nothing is lost: it is sent later.

### Money and AI calls are accounted for
AI features use credits. Credits are reserved before a call, then settled or released after it. A job that dies part-way has its reservation released by a regular clean-up.

### Every feature has a switch
New features ship switched off and are turned on when they are ready. Many can be changed from the admin app without a new release.

## Security habits

- All outside input is checked against a schema at the edge of the system.
- Access is decided on the server, beside the data, never only in the interface.
- Addresses supplied by users are blocked from reaching private networks.
- Uploaded files are safety-checked before they are parsed or stored.
- Sensitive staff actions ask for a fresh sign-in.
- Secrets, CVs and personal details are kept out of logs.
