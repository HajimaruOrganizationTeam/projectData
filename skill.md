---
name: ro-le-project-context
description: Project context, proposed MVP1 scope, design artifacts, and open decisions for the RO-LE job marketplace.
---

# RO-LE project context

Use this document when discussing or designing the RO-LE project. Update it when new project information or decisions are provided. Treat it as a planning handoff, not proof that the application has been implemented. Distinguish confirmed requests and proposed features from examples, mockups, and decisions that still need validation.

## Communication and deliverable language

- Chat with the user in English only.
- Generate documents, page content, or other deliverables in Thai only when the user explicitly requests Thai; this does not change the English-only conversation rule.
- Always ask the user for any data or information that is unknown, missing, ambiguous, or required to continue. Do not guess or invent project details.

## Repository context

- Backend: [final-project-backend-ro-le](../final-project-backend-ro-le/), with its own [skill.md](../final-project-backend-ro-le/skill.md).
- Frontend: [final-project-frontend-ro-le](../final-project-frontend-ro-le/), with its own [skill.md](../final-project-frontend-ro-le/skill.md).
- Read the relevant repository's skill.md when working on that repository.
- Before any task that needs repository data, check that both directories are available and accessible in the current context. If either is missing or inaccessible, warn the user which directory is unavailable and stop the repository-dependent task; do not guess or substitute the planning notes for repository data.
- For implementation details, inspect the relevant repository rather than assuming the proposed architecture or features below are already implemented.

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

### Sprint 1 acceptance criteria confirmed in Confluence

The following requirements are the current acceptance-criteria baseline for Sprint 1. Treat them as confirmed requirements when assisting with implementation, testing, or review. The Confluence pages remain the source of truth if a later revision conflicts with this summary.

- For the complete page-by-page acceptance criteria, read [Sprint 1 Acceptance Criteria](sprint1-acceptance-criteria.md). Read the relevant page section before implementing or reviewing Landing, Login, Register, Forgot Password, or Create New Password.

- **Landing:** `/landing` displays the two entry paths, “Find a job” and “Hiring Talent”. They navigate to `/login` with the initial role `Job Seeker` or `Employer`, respectively. Landing does not read or write user data in the database. Future Landing APIs must use `/api/v1.0/`.
- **Login:** `/login` supports username/email plus password login and Google login. The user selects exactly one role: `Job Seeker` or `Employer`. The selected role must match the account role. Required-field validation, password show/hide, loading state, duplicate-submit prevention, forgot-password navigation to `/forgotPassword`, and register navigation to `/register` are required. Successful login creates a session/token and updates `use_status` to `1`; failed login must not create a session or update `use_status`.
- **Register:** `/register` supports selecting one role, username, email, password, confirm password, and Google signup. Username and email must be unique, passwords must match, and successful registration uses `POST /api/v1.0/register`. The current post-registration redirect is `/login`. A future Profile Creation page will replace this redirect. On successful registration, the database values that must be set are `userid`, `username`, `password`, `use_status`, `is_register_with_google`, `th_name`, `th_lastname`, `en_name`, and `en_lastname`. The name fields will be added to the UI later and are not mandatory in the current UI acceptance criteria.
- **Forgot Password:** `/forgotPassword` accepts a registered email and uses `POST /api/v1.0/forgot-password`. The system sends a password-reset link by email. The link must contain a secure, expiring, single-use token. Responses must not reveal whether an email exists in the system.
- **Create New Password:** The reset link opens the Create New Password page. The page accepts a new password and confirmation, supports show/hide controls, validates that the values match, and uses `POST /api/v1.0/reset-password`. A valid reset changes the password to a hash, invalidates the token, and redirects to `/login`. Invalid, expired, or reused tokens must not change the password.
- **Automation:** Every interactive or test-relevant UI element on these pages must have a unique, stable, descriptive `data-testid`.
- **API convention:** Feature APIs use the common base path `/api/v1.0/`, appropriate HTTP status codes, and consistent JSON success/error responses. Passwords, reset tokens, Google tokens, and other secrets must not be logged or returned to the UI.
- **Device scope:** Sprint 1 UI acceptance criteria target Desktop. Mobile and Tablet are outside the current Sprint 1 scope.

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
- **Credential safety:** Previously shared R2 credentials were exposed and should be revoked and replaced. Never record credential values in this document.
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
- [Forgot password](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=203-1974) and [reset password](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=209-1088): editable desktop designs on MVP1 UI Design.
- [Seeker job description](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=203-1796): editable desktop design using the portal's example listing. The buttons are design elements, not verified prototype interactions.
- [Sprint 2–4 design drafts](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=208-1123): company profile, create job, and seeker application/resume screens, imported as separate groups inside one frame in the employee section. Text and vector layers are editable; these are static mockups with illustrative content, not verified prototype interactions.

### UI inventory: MVP1 UI Design

Snapshot inspected on 22 December 2026: the 16 frames available in the MVP1 UI Design prototype, plus the 16-card MVP1 UI Mockups planning sheet. Links below point to the design frames. Labels, placeholders, example values, and visible states describe the mockups, not implemented functionality or approved requirements. Do not infer validation, data persistence, or navigation from a visible control.

The hidden pitch overview was not fully inspected. The ComponentPage layer names were inventoried below, but each component and variant was not individually audited. The previously imported Sprint 2–4 draft group was not independently audited against its source. Consequently this is not a complete audit of every layer in the Figma file.

#### Shared entry and account screens

- [Landing](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=125-992): Project RoLe navigation with FindJobs, Company, Sign in, and Create account. The hero says “A better way to find work that fits your life,” mentions full-time, part-time, contract, and project work, and highlights flexible work. Two paths are shown: Find a job / “I'm looking for work” and Hiring Talent / “I'm hiring,” with short descriptions for job seekers and employers.
- [Seeker login](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=125-881) and [employer login](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=34-1025): “Sign in to JobFinder”; a select-one role choice for Job seeker or Employer; Username (“Enter your username”); Password (“Enter your password”) with Show and Forgot password?; Log in, Log in with Google, and Register. The shared promotional panel shows Project RoLe, a featured example Customer Support Associate role at Northstar Health, PART-TIME, remote, weekday schedule, and hourly pay.
- [Seeker registration](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=125-755) and [employer registration](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=34-1105): “Create your account”; select-one role choice; Username (“Choose a username”), Email address (“Enter your email address”), Password (“Create a password”), and Confirm password (“Re-enter your password”), with Show on both password fields. Controls read “Registered”, “Sign up with Google”, and “Log in”. The promotional panel mentions discovering flexible opportunities, applying or hiring with confidence, and keeping next steps organized.
- [Forgot password](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=203-1974): ACCOUNT RECOVERY, “Forgot your password?”, instructions to enter an email to receive a reset link, Email address, “Enter your email address”, Send reset link, and Back to log in. It reuses the example-listing promotional panel.
- [Reset password](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=209-1088): ACCOUNT RECOVERY, “Create a new password”, guidance to choose a password not used before, New password and Confirm new password with corresponding placeholders and Show controls, Reset password, and Back to log in. It reuses the example-listing promotional panel. The text is design copy, not a confirmed password policy.

#### Employer screens

- [Employer portal](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=140-1259): Project RoLe navbar, My jobs, Talent attended, + Create new job, and an example user dropdown showing Jordan Lee, Head of Human Resource, and Test Company Limited. “Your open jobs” has another + Create New Job control, Most recent, Open position, and “5 Open”. Five repeated example cards show Customer Support Associate, Northstar Health, PART-TIME, OPEN, remote / weekday schedule / ongoing, posted two days ago, 18 applicants, and View Application. The sample company in the header and body differs.
- [Employer portal with profile menu](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=140-3446): the same workspace and cards, with My Profile, Account Setting, and Sign off displayed in the user menu.
- [Company profile](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=213-1614): Back to dashboard; Company profile; company information and a note that details appear on published jobs. Fields show Company name (Northstar Health), Industry (Healthcare), Company size (“Select company size”), Website (`https://example.com`), Location (“City, region or remote”), and About the company (“Describe your mission, team and workplace.”). Company logo has Upload logo and square-image guidance; additional controls are Upload Company Document and Save Change. Profile tips suggest adding a logo and description and keeping location and website current. The employer navbar is also present.
- [Create job](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=213-1613): Back to jobs, “Create a job”, and Job details. Fields and placeholders are Job title * (“e.g. Customer Support Associate”), Work type * (“Select work type”), Workplace * (“Remote, hybrid or on-site”), Location (“City or region”), Schedule (“e.g. Weekdays”), Duration (“e.g. 3 months or ongoing”), Pay range (“Minimum – maximum”), Pay basis (“e.g. Per hour”), Required Skills * with Add, and Job description * (“Describe the role, responsibilities and requirements.”). A note marks required fields. The Publish your job panel offers Publish Your Jobs and Save draft, with review and draft guidance and an explicit “publishing rules need confirmation” disclaimer. The employer navbar includes + Create new job.
- [Required Skills modal](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=213-1615): centered over the create-job screen, with a top-left X, “Required skills”, “Find and select the skills needed for this job.”, Search skills field (“Search by skill name”), Search button, and Search results / “Select the skills that apply”. The example list shows Communication selected, Customer service, Problem solving, and Teamwork; the footer shows “1 skill selected” and Add skills. The prototype was tested: clicking Required Skills opens this frame and clicking X goes back. Search, changing selections, and Add skills remain static design elements; the open/close transition navigates between full-screen frames rather than proving a production overlay.

#### Job-seeker screens

- [Seeker portal](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=23-2044): Project RoLe navbar, Find jobs, Find company, and an example Alex Somchai profile dropdown. The hero says “Find work that works for you” and describes open, part-time, and flexible opportunities. Search inputs are “Search roles, companies, or skills” and Location, followed by Search. Open opportunities shows Most recent and “5 JOBS”. Five repeated cards show Customer Support Associate at Northstar Health, PART-TIME, REMOTE, remote / weekday schedule / ongoing, pay basis shown, `$24–$30 / hour`, and View Job Description.
- [Seeker portal with profile menu](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=140-2964): the same portal with My Profile, Account Setting, and Sign off displayed in the user menu.
- [Job description](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=203-1796): Back to jobs; example Northstar Health Customer Support Associate with PART-TIME, REMOTE, `$24–$30 / HOUR`, remote / weekday schedule / ongoing, Apply now, and Save job. “About the role” introduces the example role; “What you'll do” lists responding to questions, resolving issues, and keeping notes / collaborating; “What we're looking for” lists communication, reliability, and digital / independent-work skills; “What this role offers” lists remote weekdays and part-time hourly pay. Job overview repeats pay, job type, workplace, schedule, and duration. About the company includes an example summary and View company profile; a final callout repeats Apply now.
- [Seeker profile](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=196-862): seeker navbar and a profile header with a placeholder name, contact / website placeholders, personal summary, and Open to work. Working history, “Educaton history”, and Certificate sections contain placeholder records; working history and certificates show “see more”. Skills shows repeated SKILLS tags and Edit. Language shows Thai / Native, English / “Intermidate”, and “Japaness” / Beginner, with Edit. Resume shows Resume.pdf, “Edit since X month ago”, “Entrepreneurs can see this resume !”, Download, and Edit. “About your next role” has Edit and example availability (2 Months), preferred role titles, work type (Full time, Casual), preferred locations, right to work (Thailand / Thai citizen), salary expectation (THB XX,000 monthly), and classification of interest (Information & Communication Technology / Testing & Quality Assurance). Preserve the distinction between these placeholder labels and the separately stated resume-access rules.

#### Named UI components by presented frame

The following names are exposed by the Figma prototype for the 16 presented frames above. They supplement the visible controls and content listed for each screen; not every field, icon, or shape has an exposed component name. Names describe Figma layers or component instances, not necessarily application components or working interactions. Preserve the Figma spelling when searching the design.

| Frame | Named components / instances observed |
| --- | --- |
| Landing universal | `shortButton` for Find a job and Hiring Talent. The navigation, hero, entry cards, and work-type strip are described above. |
| Login seeker | `Login Banner`, `UnselectedEmplyeeButton`, `SelectedJobSeekerButton`, `userNameInputField`, `passwordInputField`, `ShowPasswordIcon`, `LoginButton`, `loginWithGoogle`, `registerButton`. |
| Register seeker | `RegisterBanner`, `UnselectedEmplyeeButton`, `SelectedJobSeekerButton`, `userNameInputField`, `emailInputField`, `createPasswordInputField`, `reEnterPasswordInputField`, two `ShowPasswordIcon` instances, `UtilLongButton`, `SignupWithGoogle`. |
| Login employee | `Login Banner`, `SelectedEmployeeButton`, `UnselectedJobSeekerButton`, `userNameInputField`, `passwordInputField`, `ShowPasswordIcon`, `LoginButton`, `loginWithGoogle`, `registerButton`. |
| Register employee | `RegisterBanner`, `SelectedEmployeeButton`, `UnselectedJobSeekerButton`, `userNameInputField`, `emailInputField`, `createPasswordInputField`, `reEnterPasswordInputField`, two `ShowPasswordIcon` instances, `UtilLongButton`, `SignupWithGoogle`. |
| Forgot password | `Login Banner`; the email field, Send reset link, and Back to log in are visible elements described above, but their component names were not exposed in the prototype. |
| Reset password | `Login Banner`; the two password fields, Show controls, Reset password, and Back to log in are visible elements described above, but their component names were not exposed in the prototype. |
| Employee portal | `+CreateNewJobButton`, `EmployeeNameBanner`, `EmployeeBusiness Logo`, five `EmployeeJobCard` instances, and `shortButton` instances for the create-job and card actions. |
| Employee portal, expanded profile menu | The employee portal components above, plus `EmployeeNameBannerWithDropdown`, `ProfileIcon`, `SettingIcon`, and `SignOutIcon`; `EmployeeNameBanner` is nested in the dropdown banner. |
| Company profile | `employeeNavbar`, `EmployeeNameBannerWithDropdown`, nested `EmployeeNameBanner`, `EmployeeBusiness Logo`, `Upload Logo Button`, `Upload Company Document`, and `Save Change Button`. The company information fields and profile tips are listed above. |
| Create Jobs | `employeeNavbar`, `+CreateNewJobButton`, `EmployeeNameBannerWithDropdown`, nested `EmployeeNameBanner`, and `EmployeeBusiness Logo`. The editor also exposes `Save Draft Button`, `Publish Your Jobs Button`, `Publish Your Job Tips`, `Section Header`, and `Header With Back Arrow`; individual form fields are listed above. |
| Create Jobs Skill Modal | The create-job backdrop contains `employeeNavbar`, `+CreateNewJobButton`, `EmployeeNameBannerWithDropdown`, nested `EmployeeNameBanner`, and `EmployeeBusiness Logo`. The imported modal's header, X, search controls, four selection rows, count, and Add skills control are listed above; these are vector/text elements rather than separately named component instances in the prototype. |
| Seeker portal | `JobSeekerBusinessLogo`, `JobSeekerNameBanner`, five `JobSeekerJobCard` instances, and `shortButton` instances within the cards. The search controls are listed above. |
| Seeker portal, expanded profile menu | `JobSeekerBusinessLogo`, `JobSeekerNameBannerWithDropdown`, nested `JobSeekerNameBanner`, `ProfileIcon`, `SettingIcon`, `SignOutIcon`, five `JobSeekerJobCard` instances, and card `shortButton` instances. |
| Seeker Job Description | `JobSeekerBusinessLogo` and `JobSeekerNameBanner`; the job header, badges, action controls, description sections, overview, and company panel are listed above. |
| Seeker My profile | `JobSeekerBusinessLogo`, `JobSeekerNameBannerWithDropdown`, nested `JobSeekerNameBanner`, `description under seeker name`, two `jobHis`, two `eduHis`, two `certHis`, three `skill set`, three `language`, `Resume`, and nested `Download Button`. The section content and Edit controls are listed above. |

This mapping covers named instances exposed in the prototype, not an exhaustive Figma layer tree, hidden pitch screens, component properties, or unpresented drafts. Reinspect the relevant Figma frame before pixel-accurate implementation or when component details are missing.

#### Hidden pitch layers inspected in the editor

The hidden, locked `jobfinder-pitch-ui` frame contains 12 nested screens, `screen-01` through `screen-12`. Its note says the desktop pitch treats work schedule as job information and excludes shift planning and attendance tracking. The editor layer names below are from a partial inspection; these are example concepts, not confirmed requirements.

- **screen-12 — Assessment builder:** JobFinder header with Find jobs, Flexible work, For employers, Sign in, and Create account; employer workspace navigation with Overview, Job postings, Applicants, Talent search, Assessments, and Team; example hiring-admin identity; draft assessment heading and description. The form contains Question 1, a MULTIPLE CHOICE label, a question prompt, answer options, a correct-answer marker, Add answer option, scoring at one point for the correct answer, Add another question, and Attach to a job with an example role. Candidate-experience copy places the assessment after pre-screen questions and before application submission. Settings include Show score to candidate and One attempt per application, followed by Save assessment. Do not treat these pitch options as settled assessment rules.
- **screen-11 — HR team & permissions:** employer workspace navigation and example hiring-admin identity; Your hiring team; Invite teammate; Team members table with member, role, access, and “3 active”; example Admin / Full access and Recruiter / Hiring rows; Permission levels describing admin and recruiter duties; company-scoped access and ownership-check guidance; Review permissions. This older pitch copy is not a substitute for the later HR approval rules above.
- **screen-09 — Applicant review:** employer workspace navigation and hiring-admin identity; an example Customer Support Associate / part-time role; candidate search, All statuses, Screening, and Applied date filters; Candidates / “48 applicants”; table columns Candidate, Experience, Applied, and Status; example candidates and Open actions. Sample status labels include New, In review, Assessment, and Interview. These are pitch examples, not the approved application status model.
- **screen-08 — Create a job posting:** employer workspace navigation, hiring-admin identity, and DRAFT label; Role details with job title, department, location, work type choices (part-time, fixed-term contract, project-based), schedule, duration, pay basis, and pay range; Application flow with pre-screen-question and multiple-choice-assessment options; Publish checklist for role details, work arrangement, and questions; example preview card; Save draft, Continue, and Publish job.
- **screen-07 — Employer dashboard:** employer workspace navigation and hiring-admin identity; greeting and Create a job; metric cards for open jobs, new applicants, in review, and interviews, with example counts and comparison text; recent applications with role, candidate, date, and example status; View all; Jobs at a glance with example work types, applicant counts, and Manage.
- **screen-06 — Application tracker:** JobFinder header; Your applications; summary cards for total applications, in review, interviews, and updates this week; Recent applications and Filter; table columns Role, Work type, Applied, Status, and Next step. Example rows show submitted, in review, interview, and not selected states with View details, View update, or Prepare actions. Counts and statuses are illustrative.
- **screen-05 — Application flow:** JobFinder header; example role and employer; Your application with Resume, Questions, and Review steps; Attach your resume with an example uploaded PDF and Replace; two employer questions with example answers; profile-sharing checkbox and explanatory copy; Continue to review. A side panel shows the application steps, review/submit, and assessment-included guidance.
- **screen-04 — Candidate profile:** JobFinder header; example candidate and role/location; Open to work and profile completeness; Preview profile and Edit profile; Experience with two example entries and Add experience; Skills tags for customer care, communication, problem solving, and CRM tools; Availability; Profile visibility. Visibility wording in this pitch is illustrative and must be reconciled with the resume-access rules above.

Hidden `screen-01`, `screen-02`, `screen-03`, and `screen-10`, as well as unpresented drafts and the complete layer trees, remain unaudited.

### UI inventory: MVP1 UI Mockups planning sheet

The [planning sheet](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-3) contains 16 compact concepts. Its shared JobFinder header shows Find jobs, Flexible work, and Companies. Its footer explicitly excludes My work schedule, shift management, attendance tracking, and timesheets; the cards are proposals, including generic statuses and permissions that may predate later decisions.

1. **Role entry:** Find a job / Continue as job seeker; Hire talent / Continue as employer; flexible-work categories part-time, fixed-term contract, and project-based; Explore jobs and Sign in.
2. **Account access:** Create account with email, password, and confirmation; Sign in with email, password, and Remember me; password recovery by email / Send reset link; choose role.
3. **Candidate profile:** name, headline, location, experience / employer / dates, skills, availability, open-to-work on/off, and Edit details, Add experience, Add skill, Save profile.
4. **Job search:** role / keyword / skill and location search; part-time, fixed-term contract, and project-based filters; separate schedule, duration, location, and pay-basis filters; Apply filters, More filters, and View job on a result.
5. **Job detail:** employer and role summary, description and requirements, work type, schedule, duration, location, pay basis, pre-screen questions, optional-assessment indicator, Apply now, Save for later, and Share job link.
6. **Apply:** upload, select, and review a resume; answer employer pre-screen questions; optional multiple-choice assessment; review and submit. The card states applications to closed jobs are blocked.
7. **My applications:** application list with job, employer, applied date, and example Submitted / In review / Updated statuses; details and screening-answer summary; completed / pending assessment result; empty-state prompt to Find jobs.
8. **Employer account:** work email and password; company name, industry, location, and about; invitation and role choice; company-scoped access. Controls include Create account, Save company, Invite member, and Continue.
9. **Employer dashboard:** counts for open jobs, new applicants, and applications in review; recent applications and status changes; job shortcuts and opted-in talent search.
10. **Manage jobs:** job list with title, work type, location, and example Draft / Published / Closed states; edit, publish, close, applicant count, view applicants, and create job.
11. **Create / edit job:** title, description, requirements; work type; separate schedule, duration, location, and pay basis; pre-screen questions and optional assessment; Save draft and Publish job.
12. **Applicant list:** candidate, applied date, status, and screening answers; status, work experience, and date filters; authorized resume access / selected downloads; status actions and duplicate / closed-job guardrail copy.
13. **Applicant details:** candidate profile, skills, experience, availability, resume, pre-screen answers, optional assessment responses and score, and current / next status with Update status. Resume and profile access are subject to authorization.
14. **Talent search:** skills, availability, and ready-to-start filters; visible candidate result with profile summary and availability; authorized resume access / selected downloads and consent reminder.
15. **HR team:** company member list with name, email, and role; invite by email, select admin / recruiter, edit role, review access, and company ownership guardrail. The card's generic role copy is not a substitute for the more specific approval rules above.
16. **Assessments:** multiple-choice question prompt and options; choose correct answer and automatic scoring; attach an optional assessment to a job; candidate completion during application; review responses and score.

### ComponentPage layer inventory

The visible top-level layer names include Upload Logo Button, employeeNavbar, EmployeeBusiness Logo, NaviMenu, navbarBody, Resume, Download Button, language, skill set, certHis, description under seeker name, eduHis, jobHis, EmployeeJobCard, JobSeekerJobCard, shortButton, reEnterPasswordInputField, createPasswordInputField, emailInputField, registerButton, passwordInputField, userNameInputField, ShowPasswordIcon, SignupWithGoogle, selected and unselected seeker / employee buttons, RegisterBanner, Login Banner, loginWithGoogle, EmployeeNameBannerWithDropdown, ProfileIcon, SettingIcon, SignOutIcon, and CompanyIcon. Generic Frame and Rectangle layers also exist. Names alone do not establish variant behavior or complete component coverage.

The user requested UI for Sprint 1–4 work, skipping existing UI. On 22 December
2026, the MVP1 UI Design page contained seeker and employer login and
registration, landing, password recovery, seeker and employer portals and
profile menus, seeker profile, and seeker job description frames. A pitch
overview and an earlier mockups page also exist; their concepts should be
checked before deciding whether a screen is already sufficiently designed.
Compare the Sprint 1–4 plan and existing frames before creating missing screens;
do not treat a frame's name alone as proof that its contents are complete.
The three drafts above were added through the Figma editor without MCP. This
request remains unfinished: the sprint board and existing designs have not
been fully audited for duplicate or missing states. In particular, verify job
editing, publishing and closing, flexible-work search and filters, application
validation and closed/duplicate-job states, and secure resume-access flows
against the existing designs before creating any additional screens.

The added screens were imported as editable SVG/vector and text layers in Figma. They are not a functioning application. The Required Skills open/back prototype interaction was verified as described above; other controls should not be assumed interactive. Example job listings, company names, profiles, counts, salaries, and detailed permissions in mockups are illustrative, not verified product data or approved acceptance criteria.

### Specific UI requests

- **Login:** Username and password fields; show-password control; Google login; register button; role selection checkboxes for job seeker/employer; banner; and forgot-password link. The role selection is visually presented as selecting one role.
- **Registration:** Matching visual style, role selection, username, email, password and confirmation, Google signup, and login link.
- **Job seeker portal:** Green/white; vertically listed open jobs; navbar with app logo, logged-in user, and **Find jobs** / **Find company** menus.
- **Employer portal:** Orange/white; vertically listed open jobs belonging to the employer's company; navbar with app logo, logged-in user, **Talent attended**, and **Create new job**.
- The user wants polished full-size UI suitable for pitching, not merely a repeated compact wireframe overview.
- Google sign-in and username/email/password authentication were subsequently requested for MVP1; the detailed authentication model remains to be defined.

### Sprint 1 Confluence acceptance-criteria pages

The Sprint 1 acceptance criteria are documented in Confluence under the **Sprint 1** folder in the Software Development space. The criteria are intentionally split by web page rather than describing detailed visual UI:

- [Sprint 1 folder](https://silpakorn-team-t5mya1gy.atlassian.net/wiki/spaces/SD/folder/2129952)
- [Landing](https://silpakorn-team-t5mya1gy.atlassian.net/wiki/spaces/SD/pages/2129955/Sprint+1+-+Landing)
- [Login](https://silpakorn-team-t5mya1gy.atlassian.net/wiki/spaces/SD/pages/2162693/Sprint+1+-+Login)
- [Register](https://silpakorn-team-t5mya1gy.atlassian.net/wiki/spaces/SD/pages/2129975/Sprint+1+-+Register)
- [Forgot Password](https://silpakorn-team-t5mya1gy.atlassian.net/wiki/spaces/SD/pages/2064403/Sprint+1+-+Forgot+Password)
- [Create New Password](https://silpakorn-team-t5mya1gy.atlassian.net/wiki/spaces/SD/pages/2064423/Sprint+1+-+Create+New+Password)

All five pages reference the approved [MVP1 UI Design Figma file](https://www.figma.com/design/3S0Es1W5bACmqbZnx5CnsE/JobFinderProject?node-id=14-927&p=f&t=X7US06QKkxu7Ovkq-0). The original combined [Sprint 1 Acceptance Criteria page](https://silpakorn-team-t5mya1gy.atlassian.net/wiki/spaces/SD/pages/2129921/Sprint+1+Acceptance+Criteria) remains as a summary; the split pages are the page-level source for Sprint 1 acceptance review.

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
