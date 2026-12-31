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

Everyone starts from one dashboard that shows where their search stands and what to do next. The pictures below are from the live product on 31 December 2026.

![Member dashboard](screenshots/dashboard.png)

### Find work abroad

People search live jobs by country, work model, experience and visa sponsorship. Every listing is cleaned into one format, so a role from any source reads the same way.

![Job search, with one role open beside the list](screenshots/member-jobs.png)

They can also start from a place. Each country shows its live roles, and filters pick out jobs open to applicants in Africa or anywhere in the world.

![Browsing jobs by country](screenshots/countries.png)

### Find funding

Scholarships can be filtered by degree level, by whether they are fully funded, and by whether they need a language test. Each one links to its official page.

![Scholarships that are open now](screenshots/scholarships.png)

### Check and tailor a CV

Many employers use software to filter CVs before a person reads them. The ATS studio scores a CV, then tailors it to one job. It shows every change and leaves the original as it was.

![The ATS studio, where a CV is checked and tailored](screenshots/cv-check.png)

Cover letters, essays, deadlines and a tracker for every application sit alongside it.

### Prepare for the interview and the offer

Interview practice builds questions from the job itself and gives feedback on each answer.

![Setting up interview practice for a role](screenshots/interview-prep.png)

When an offer comes, the salary tool turns a target and some evidence into a script people can edit.

![Planning a salary conversation](screenshots/salary.png)

### Learn to code

There are narrated, interactive courses in HTML and CSS, JavaScript, Python, AI engineering and Go.

![Learn to code](screenshots/learn.png)

Each lesson opens with a short animated story that introduces one idea.

![A lesson opens with an animated story](screenshots/lesson.png)

Then the idea moves into a real code editor beside the page it builds. The narration follows the code, and the learner can stop at any point, change it and run it. After that they predict what code will do, write their own, and fix the same mistake in a realistic app.

![The lesson editor: JavaScript on the left, the page it builds on the right](screenshots/lesson-editor.png)

### Ask people who have done it

Community groups and live messaging connect people with others a step ahead of them.

![The community home page](screenshots/community.png)

### Stand out and stay organised

A CV can become a personal website on its own address. A document vault keeps certificates ready to attach, with expiry reminders.

![The document vault](screenshots/documents.png)

### Behind the scenes

- **Partners:** employers and institutions submit listings, which staff review first.
- **Admin app:** moderation, job sources, members, credits, usage, audit history and feature switches.

### Built, not switched on yet

- **Browser extension** that fills in application forms and always leaves the final Submit to the person. An automated test fails the build if a way to submit is ever added.
- **Apply agent** that works through application forms in a cloud browser.
- **Mobile app** (React Native).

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
