# CareerLada

**A platform that helps people find jobs, scholarships and visa sponsorship abroad, and apply with a strong CV.**

[**Visit the live site: careerlada.com**](https://careerlada.com) · Designed and built by [Daniel Emenike](https://github.com/danieloemenike)

> The product's source code is private. This repository shows what it does, how it is built, and how I solved some of its harder problems, with small code samples you can run.

![CareerLada home page](screenshots/home.png)

## At a glance

| | |
| --- | --- |
| **Jobs** | About 89,000 live roles on 31 December 2026, from many sources, in one format |
| **Courses** | 5 programming courses planned at 650 lessons, 549 of them ready |
| **Codebase** | Go API, two Next.js apps, a Python service, a browser extension and a mobile app in one repository |
| **Tests** | More than 2,300 test files |
| **Database** | 399 versioned PostgreSQL migrations |

## What it does

### Live today

| Area | What people can do |
| --- | --- |
| **Jobs** | Search and filter by country, work model, visa sponsorship and "open to Africa"; save searches and get alerts |
| **Scholarships** | Browse funding by degree level, deadline and funding type |
| **CV tools** | Upload a CV, build or edit one, and check it against a job the way applicant tracking systems do |
| **Applications** | Cover letters, essays, deadlines and a tracker for every application |
| **Interviews** | Interview preparation and salary negotiation help |
| **Portfolio sites** | Turn a CV into a personal website on its own address |
| **Document vault** | Keep certificates and documents, with expiry reminders |
| **Community and messages** | Groups, live messaging and presence, with reporting and moderation |
| **Learn** | Interactive, narrated courses in HTML and CSS, JavaScript, Python, AI engineering and Go |
| **Partners** | Employers and institutions submit listings, which staff review first |
| **Admin app** | Moderation, job sources, members, credits, usage, audit history and feature switches |

### Built, not switched on yet

- **Browser extension** that fills in application forms and always leaves the final Submit to the person. An automated test fails the build if a way to submit is ever added.
- **Apply agent** that works through application forms in a cloud browser.
- **Mobile app** (React Native).

## Screenshots

Taken from the live product on 31 December 2026, using a new account.

| Dashboard | Job search |
| --- | --- |
| ![Member dashboard](screenshots/dashboard.png) | ![Job list with one job open](screenshots/member-jobs.png) |

| Jobs by country | CV check |
| --- | --- |
| ![Jobs by country](screenshots/countries.png) | ![CV check against a job](screenshots/cv-check.png) |

| Interview practice | Salary negotiation |
| --- | --- |
| ![Interview practice](screenshots/interview-prep.png) | ![Salary negotiation](screenshots/salary.png) |

| Community | Document vault |
| --- | --- |
| ![Community](screenshots/community.png) | ![Document vault](screenshots/documents.png) |

| Learn to code | Inside a lesson |
| --- | --- |
| ![Learn page](screenshots/learn.png) | ![An animated, narrated lesson](screenshots/lesson.png) |

<details>
<summary>Public pages, no account needed</summary>

| Jobs | Scholarships |
| --- | --- |
| ![Public job search](screenshots/jobs.png) | ![Scholarships](screenshots/scholarships.png) |

</details>
## How it is built

```mermaid
flowchart LR
    V[Visitors] --> W[Website<br/>Next.js on the edge]
    S[Staff] --> A[Admin app<br/>Next.js, private access]
    W --> P[Reverse proxy]
    P --> API[Go API]
    A --> API
    API --> DB[(PostgreSQL)]
    API --> R[(Redis<br/>limits and cache)]
    API --> F[(Object storage<br/>CVs and media)]
    API <--> Q[[NATS JetStream<br/>job queues]]
    Q <--> BG[Background work<br/>crawling, AI runs, clean-up]
    API --> RT[Realtime gateway<br/>WebSockets]
    API --> PY[CV parser<br/>Python]
    API --> AI[AI providers<br/>through one gateway]
```

| Layer | Technologies |
| --- | --- |
| Web and admin | TypeScript, React 19, Next.js 16, Tailwind CSS, TanStack Query, Zustand, Zod, Three.js |
| API and workers | Go, chi, PostgreSQL, Redis, NATS JetStream, Centrifugo |
| CV parsing | Python, FastAPI, OCR for scanned files |
| Extension and mobile | Chrome Manifest V3, React Native (Expo) |
| Running it | Docker, Caddy, Cloudflare, AWS, GitHub Actions, Prometheus metrics |

More detail: [how the system is put together](ARCHITECTURE.md).

## Problems I solved

1. [One slow website held up every other check](case-studies/01-fair-link-checks.md)
2. [Live pages crashed, but never on my computer](case-studies/02-edge-memory-limit.md)
3. [A clean-up job that failed every two seconds](case-studies/03-conflicting-database-rules.md)
4. [Alerts people will not learn to ignore](case-studies/04-quiet-alerts.md)

## Code samples

Small, self-contained versions of two ideas from the case studies. They use only Go's standard library.

- [`samples/fairqueue`](samples/fairqueue): share workers fairly between websites
- [`samples/containeralerts`](samples/containeralerts): decide when a stopped service is worth an alert

```bash
cd samples
go test ./...
```

## Talk to me

I am happy to walk through the real codebase on a call. Reach me through my [GitHub profile](https://github.com/danieloemenike).

---

© 2026 Daniel Emenike. All rights reserved. Shared for viewing and evaluation.
