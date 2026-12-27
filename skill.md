---
name: cpsu-cooperative-job-watch-mvp1
description: Project context and MVP1 scope for CPSU Cooperative Job Watch 2570.
---

# CPSU Cooperative Job Watch 2570 — MVP1

## Assistant instructions

- Chat with the user in English only.
- Generate documents, page content, or other deliverables in Thai only when the user explicitly requests Thai.
- Treat this document as the current project scope and planning reference.
- Do not invent requirements, implementation details, integrations, or decisions that are not stated here. Ask the user when required information is missing or ambiguous.
- Distinguish confirmed MVP1 requirements from optional features and future ideas.

## Project scope

For an 8-week project, MVP1 focuses on one complete workflow:

> Teacher sends a document request → student submits a file → teacher reviews and approves or requests revision.

## MVP1 features

### 1. Authentication

- Student and teacher login
- Role-based access control
- Logout
- Basic password reset or administrator password reset

### 2. Student dashboard

- View internship status
- View assigned teacher
- View announcements
- View required documents and deadlines
- Upload documents
- View submission status and teacher feedback
- Download teacher-provided files

### 3. Teacher dashboard

- View assigned students
- View each student's internship status
- Create document requests
- Upload forms or instructions
- Review uploaded files
- Approve, reject, or request revision
- Add comments or feedback
- Send announcements to assigned students

### 4. Document management

Each document should include:

- Document name
- Description
- Deadline
- Required or optional status
- Uploaded file
- Submission date
- Status:
  - Not submitted
  - Submitted
  - Needs revision
  - Approved
- Teacher comment
- Version history, if possible

### 5. Internship status

Use this status workflow:

```text
Not started
→ Searching for internship
→ Company selected
→ Waiting for approval
→ Internship approved
→ In progress
→ Completed
```

### 6. Public landing page

Keep the current job-watch features:

- Browse job announcements
- Search and filter jobs
- View job details
- Open the original application link
- Save jobs locally or for logged-in users

### 7. Basic administration

- Create student and teacher accounts
- Assign students to teachers
- Add, edit, and delete announcements
- Manage required document types

## Recommended MVP1 pages

1. Public landing page
2. Login page
3. Student dashboard
4. Teacher dashboard
5. Student detail page for teachers
6. Document submission page
7. Announcement/job detail page
8. Basic administrator page

## Features excluded from MVP1

Do not build these within the first 8 weeks:

- AI job matching
- Real-time chat
- Native mobile application
- Complex analytics
- Automated email notifications
- E-signatures
- Company login
- Payment features
- Advanced approval workflows
- Full calendar integration

## Suggested 8-week schedule

| Week | Focus |
| --- | --- |
| 1 | Requirements, database design, and wireframes |
| 2 | Authentication and role permissions |
| 3 | Student and teacher dashboards |
| 4 | File upload, download, and storage |
| 5 | Document review and approval workflow |
| 6 | Job announcements and search |
| 7 | Testing, security checks, and UI refinement |
| 8 | Deployment, documentation, and presentation |

## MVP1 success criteria

MVP1 is successful when a real teacher can:

1. Assign a document request to a student.
2. Upload instructions or a template.
3. Review the student's submitted file.
4. Approve the file or request revisions.
5. Add feedback visible to the student.

The student must be able to:

1. Log in securely.
2. View assigned tasks and deadlines.
3. Upload the requested document.
4. See the submission status.
5. Read teacher feedback and submit a revised file.
