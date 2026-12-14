---
name: ro-le-project-context
description: Project context, proposed MVP1 scope, design artifacts, and open decisions for the RO-LE job marketplace.
---

# RO-LE project context

Use this document when discussing or designing the RO-LE project. Update it when new project information or decisions are provided. Treat it as a planning handoff, not proof that the application has been implemented. Distinguish confirmed requests and proposed features from examples, mockups, and decisions that still need validation.

## Project overview

- **Project name:** RO-LE. Earlier planning and Figma resources use the name JobFinder.
- **Product:** A two-sided job marketplace with basic applicant tracking, connecting job seekers with employers.
- **Differentiator:** Make flexible work easier to discover alongside regular listings, including part-time, fixed-term contract, and project-based opportunities.
- **Product principle:** Flexible work belongs in the existing marketplace, not a separate app. Work type, schedule, duration, location, and pay basis are separate attributes that can overlap.
- **Status:** Planning and design. The summary and mockups do not establish that the MVP, integrations, or tests have been built.

## Problems the project aims to address

These are proposed problem statements, not validated research findings:

- Job seekers spend time searching across platforms and filtering irrelevant listings.
- Flexible jobs can be difficult to discover among general listings.
- Schedules, duration, location, and pay basis are not always easy to compare.
- Candidates can lose track of applications and their status.
- Employers may manage resumes, screening answers, and applicant statuses across multiple tools.
- Finding candidates with relevant skills and availability can be difficult.
- HR team members need a shared workflow with appropriate permissions.

## Roles and access

- The launch experience has separate **Find a job** and **Hire talent** entry paths.
- Job seekers discover and apply to jobs; they cannot create employer job postings.
- Employer/HR users post jobs, manage applicants, and search visible talent; they do not use the job-seeker search and application flows.
- Enforce role separation, company ownership, and authorization on the server, not only in the UI.
- **Resume visibility:** The user says employers may see a candidate's resume if the candidate is marked **ready to work**, or if the candidate attended a job at that employer's company. Interpret "employee" in this request as employer/HR, subject to confirmation. The relationship between ready-to-work and open-to-work status, consent, and the precise meaning of "attended" need clarification.
- **HR admin:** Can adjust HR roles and approve recruiters' requested application-status changes. The admin dashboard shows pending approvals.
- **HR recruiter:** Can perform the employer workflow except changing HR roles and approving status changes. When a recruiter requests a status change, it appears as pending on the dashboard for an HR admin to approve.
- Whether an admin can reject or edit a pending request, how pending changes are shown to candidates, and how automatic job-closure changes interact with approval remain to be defined.
- Resume access must be secured and enforced server-side; visibility must not be granted merely because someone has an account.

## MVP1 features

The user confirmed the following feature scope. Detailed acceptance criteria and feasibility within the eight-sprint plan still require validation.

### Job seeker

1. Register, sign in, and reset password.
2. Manage a profile with skills, experience, availability, and open-to-work status.
3. Search the job board, filter by flexible-work terms and location, and view job details. Explicitly support discovery of part-time, fixed-term contract, and project-based work.
4. Upload a resume, apply to an open job, and answer employer pre-screen questions.
5. View application status.
6. Complete a simple assessment when an employer includes it in the application flow.

### Employer

1. Register, sign in, and manage a company profile.
2. Create, edit, publish, and close job listings. Capture work type, schedule, duration, location, and pay basis separately.
3. Review applicants, screening answers, and resumes; update application statuses; and see basic dashboard counts.
4. Search opted-in candidates by skills and availability, including ready-to-work status.
5. Download selected authorized resumes and share a job link.
6. Manage multiple HR members with basic admin/recruiter permissions.
7. Create simple multiple-choice assessments, score responses, and review results.

### Platform and operational requirements

- Enforce role separation, company ownership, candidate visibility/consent, and secure resume access.
- Prevent duplicate applications and applications to closed jobs.
- Provide a test environment, deployment, basic security/performance checks, and backups.
- Limit bulk actions to authorized resume downloads and sharing to a job link.

### Authentication

- The user specified web-based login with username, email, and password, plus Google login using JWT.
- Confirm whether users sign in with a username, email, or either; define Google account linking and the JWT issuance, storage, and expiration approach before implementation.

### Application workflow

- The user provided these status names, in the order listed: **attended**, **HR screening**, **schedule for interviewing**, **wait for interviewing**, **interviewed**, **job offer**, **job accepted**, and **denine**. **Denine** means the job application is rejected; preserve the supplied spelling until the label is confirmed.
- The normal progression is **attended → HR screening → schedule for interviewing → wait for interviewing → interviewed → job offer → job accepted**.
- An application can change to **denine** from any step, including **job accepted** as stated. Confirm whether rejection after acceptance is intended before implementation.
- Each talent may enter each of **schedule for interviewing**, **wait for interviewing**, and **interviewed** at most four times, including the first pass. After **interviewed**, HR can move to **job offer** or return to **schedule for interviewing**, subject to the limit. Confirm whether the count is per application or shared across a talent's applications.
- When a job closes, applications for that job still in **attended** automatically change to **denine**.
- A recruiter's requested status change is pending until an HR admin approves it. The admin sees outstanding approvals on the dashboard; only the admin can approve them.
- The precise meaning of **attended**, pending-change behavior, and interview scheduling details are not yet defined.

### Explicit boundaries and future ideas

- **Not in proposed MVP1:** In-app payments, shift management, and timesheets.
- The conversation considered a dedicated part-time jobs view: a pre-filtered view of the existing job board is consistent with MVP1; it need not be a separate system.
- A future **My Work Schedule** could combine actual shift times from accepted jobs and warn about overlaps, such as morning and night jobs on the same day. This is a future concept, not agreed MVP1 scope. Employer-provided shift times and the rules for overlaps would need definition.
- Attendance clock-in/out is a separate, undecided future feature. Showing or filtering a job's schedule does not mean the app manages shifts or tracks attendance.
- The label **Talent attended** was requested for an employer portal menu. Its exact meaning and behavior are not defined; do not assume it means attendance tracking.

## Proposed technical approach

- **Frontend:** React, Next.js, TypeScript, and shadcn components, with separate role-specific experiences.
- **Backend:** Go with Fiber, organized as a modular monolith with a shared API.
- **Database:** PostgreSQL hosted by Aiven for accounts, companies, profiles, jobs, and applications.
- **Hosting:** Separate Vercel deployments for the job-seeker frontend, employer frontend, and backend. Verify Go/Fiber compatibility with Vercel's deployment model before implementation.
- **File storage:** AWS S3 for secure resume storage; the user also intends to store photos and PDF files in S3, with references in PostgreSQL. Resumes should be retained until the candidate deletes them. Define deletion behavior, including backups, separately. Storing object keys rather than expiring URLs is a recommendation, not a confirmed implementation decision.
- **Cloudflare R2 demo:** The user is trying R2 as a possible file-storage option. For a demo with non-sensitive sample files, PostgreSQL can store a public R2 URL, the backend can return it, and the frontend can load it directly, for example in a PDF preview iframe. An `r2.dev` URL is suitable for testing, not production. Storing an object key instead of a full URL makes changing domains easier. Public URLs are accessible to anyone who has them; real resumes need private storage, server-side authorization, and short-lived access such as a signed URL. R2 has not been confirmed as a replacement for S3.
- **R2 upload prototype:** `r2-upload-demo` is a local-only Go/Fiber server. Run `go run .` from that directory; `POST /upload` accepts a multipart field named `file`, uploads files up to 10 MiB, and returns an object key plus a public URL when configured. It loads a Git-ignored `.env`; existing environment variables take precedence. Configure the account ID, R2 access key ID, secret access key, bucket, and optional public base URL there; never record credential values in this document or commit them. The server constructs the account-specific R2 S3 API endpoint for uploads; `r2.dev` is the public read URL, not the upload endpoint.
- **Prototype status and troubleshooting:** Mock upload tests passed, but a real upload returned R2 `401 Unauthorized`; successful R2 uploads have not yet been verified. Check the account ID, R2 access key ID and secret, bucket write permissions, and any overriding environment variables. Previously shared credentials were exposed and should be revoked and replaced. A missing multipart `file` field returns a client error. The prototype has no authentication and is not suitable for real resumes or production.
- **R2 list signature errors:** A `403 SignatureDoesNotMatch` from `ListObjectsV2` means R2 rejected the backend's signed request. In the backend Vercel project's environment variables, verify that `R2_ACCESS_KEY_ID` and `R2_SECRET_ACCESS_KEY` are the matching S3 credentials from the same R2 API token, not the API token value; check `R2_ACCOUNT_ID`, `R2_BUCKET`, bucket access, and accidental whitespace or quotes. Redeploy after changes. `R2_PUBLIC_BASE_URL` is not used for listing. Never put credential values in this document; revoke and replace exposed credentials.
- **R2 prototype Vercel deployments:** The deployment source is `./test-mock-upload-server`, with `frontend` and `backend` deployed as separate Vercel projects. Frontend deployment: https://vercel.com/hajimaru1/final-project-frontend-ro-le/952awwoqk4ZX7DJNDQJT3VfxyL8U; backend project: https://vercel.com/hajimaru1/final-project-backend-ro-le; frontend website: https://final-project-frontend-ro-le.vercel.app/. Their respective Vercel root directories are `test-mock-upload-server/frontend` and `test-mock-upload-server/backend`. The frontend points to the backend through `config.js`. The R2 bucket CORS policy must allow each frontend origin used, including the production and any preview domains, for `GET`, `PUT`, and the `Content-Type` request header.
- **Proposed modules:** Identity and roles; companies and profiles; jobs and flexible-work search; applications and applicant tracking; talent discovery; limited assessments.
- **QA tooling:** Manual UI/API testing and Postman; UI/API automation with Playwright and TypeScript; performance testing with JMeter.
- **Still to decide:** Transactional email, S3 access and upload details, deployment configuration, and related services.

The frontend, backend, database, and QA technologies above are listed in the FigJam **Tech Stack** section. Vercel, Aiven, and S3 were specified in later conversation. The architecture and module organization remain proposed.

## Team, capacity, and proposed delivery

- Team assumption: two junior full-stack developers (one backend-heavy, one frontend-heavy) and one junior manual/automation QA.
- Eight two-week sprints, approximately 16 weeks. A planning assumption of 6–7 productive days per person per sprint needs validation; no calendar start date was supplied.

| Sprint | Weeks | Planned outcome |
| --- | --- | --- |
| 1 | 1–2 | Foundation, deployment, role registration/login, smoke test |
| 2 | 3–4 | Candidate/company profiles and password recovery |
| 3 | 5–6 | Job lifecycle, flexible-work fields, job board and filters |
| 4 | 7–8 | Applications, validation, secure resume access |
| 5 | 9–10 | Applicant tracking, basic dashboard, pre-screening |
| 6 | 11–12 | Opt-in talent search, bulk authorized resume download, job-link sharing |
| 7 | 13–14 | Multi-HR permissions, simple multiple-choice assessments |
| 8 | 15–16 | Stabilization, regression, fixes, and release; no planned new features |

- Developers own code review, unit/API tests, and fixes. QA owns test design, manual testing, and Playwright end-to-end automation.
- Proposed target: approximately 10–12 stable critical-journey tests plus developer checks, run in CI with a report. This is not exhaustive coverage.
- The forecast is ambitious, not a guarantee. Re-estimate after Sprint 2; negotiate Sprint 6–7 scope first if behind. Sprint 8 is a stabilization buffer, not a catch-all.

## Design and pitch work

The original project summary describes a nine-screen desktop UI concept, a native FigJam system architecture section, eight presentation diagrams, a flexible-work features/pitch section, a sprint plan, and editable MVP1 Todos. The presentation diagrams and some posters are images, not internally editable. Diagram relationships, lifecycle states, and other unspecified details were inferred for discussion and require validation.

- [RO-LE use case diagram](./ro-le-use-case.svg): editable SVG pitch diagram of proposed MVP1 job-seeker and employer use cases. The Find company menu's behavior remains undefined.
- [State diagrams](./ro-le-state-diagram.svg): earlier proposed job-posting and abstract application lifecycles. The application diagram predates the status names, transitions, interview loop, and job-closure rule above.
- [System architecture](./ro-le-system-architecture.svg): proposed Vercel deployments, PostgreSQL, and S3 storage; the diagram predates the Aiven hosting decision, and deployment and storage mechanics require validation.
- [C4 container view](./ro-le-c4-container.svg): proposed frontends, backend, database, and external S3 storage; the diagram predates the Aiven hosting decision.
- [C4 backend component view](./ro-le-c4-component.svg): conceptual backend modules and their interactions with storage; the diagram predates the latest HR and privacy decisions, and component boundaries and inter-module calls require validation.
- [Project proposal](./RO-LE-Project-Proposal.pdf): six-page MVP1 planning draft covering the opportunity, scope, architecture, delivery plan, risks, and next steps. It predates the authentication, privacy, HR, application-status, retention, and Aiven decisions above. The FigJam Presentation Description notes have not yet been incorporated.

### Existing Figma resources

- [JobFinderProject Figma design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject)
- [JobFinderProject FigJam board](https://www.figma.com/board/JlCCfRuVSPP9U9cd0wexHA/JobFinderProject)
- [Pitch UI Design overview](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-928): 12 polished desktop screen concepts for seeker and employer journeys. An earlier **MVP1 UI Mockups** page contains a compact 16-screen planning sheet.
- [Login design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=23-1883)
- [Registration design](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=23-1963), placed next to the login design.
- [Job seeker portal](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=23-2044), placed below the login design.
- [Employer portal](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=23-2150), placed below the seeker portal.

The added screens were imported as editable SVG/vector and text layers in Figma. They are static mockups, not a functioning application or clickable prototype. Example job listings, company names, profiles, counts, salaries, and detailed permissions in mockups are illustrative, not verified product data or approved acceptance criteria.

### Specific UI requests

- **Login:** Username and password fields; show-password control; Google login; register button; role selection checkboxes for job seeker/employer; banner; and forgot-password link. The role selection is visually presented as selecting one role.
- **Registration:** Matching visual style, role selection, username, email, password and confirmation, Google signup, and login link.
- **Job seeker portal:** Green/white; vertically listed open jobs; navbar with app logo, logged-in user, and **Find jobs** / **Find company** menus.
- **Employer portal:** Orange/white; vertically listed open jobs belonging to the employer's company; navbar with app logo, logged-in user, **Talent attended**, and **Create new job**.
- The user wants polished full-size UI suitable for pitching, not merely a repeated compact wireframe overview.
- Google sign-in and username/email/password authentication were subsequently requested for MVP1; the detailed authentication model remains to be defined.

## Open decisions and next steps

- Agree detailed MVP1 acceptance criteria and scope-cut priorities.
- Re-estimate with actual team velocity after Sprint 2 and define a scope-cut order.
- Choose an email provider and CI/test environments; verify Vercel deployment compatibility and define secure S3 access.
- Define assessment rules, HR invitations and remaining approval-workflow details, and candidate visibility/consent details.
- Clarify the **Talent attended** menu and status, username versus email login, JWT handling, and whether later shift scheduling is desired.
- Review proposed diagrams and assumptions with the tech lead before development.
- Confirm whether interview-status limits are per application or per talent across applications, along with rejection after acceptance and interview scheduling behavior. Do not infer assessment result visibility or additional permissions solely from mockups.

## Source

Primary planning source: `JobFinder-Project-Conversation-Summary.pdf` in the user's Downloads folder, dated 11 December 2026, supplemented by subsequent conversation and Figma design requests. Preserve the distinction between its proposed scope and later ideas.
