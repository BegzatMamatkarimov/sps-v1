# Screens

Every screen: route, role, content top to bottom, actions, states. Texts are described in English; real strings live in `ru.json`. Visual rules: `design-system.md`. All data views have loading (skeleton), empty, error states even when not repeated below.

## Shell
**Sidebar** (240px): logo mark + "SPS" at top; nav items (icon + label, active item: `muted` background, `brand` icon); at the bottom a collapse button.
Nav by role:
- STUDENT: Dashboard `/student`, Grades `/student/grades`, Attendance `/student/attendance`, Rating `/student/rating`, Achievements `/student/achievements`, Events `/student/events`, Assistant `/assistant`
- TEACHER: Dashboard `/teacher`, Assistant `/assistant`
- ADVISOR: Dashboard `/advisor`, Students `/advisor/students`, Reviews `/advisor/reviews` (count badge of pending), Rating `/advisor/rating`
- DEAN: Analytics `/dean`, Students `/dean/students`, Events `/dean/events`
**Topbar** (56px): menu button (below 1024px), page breadcrumb, spacer, language switcher (dropdown: Русский, Қазақша, English), theme toggle (dropdown: Light, Dark, System), user menu (avatar; dropdown: name and role, Profile, Sign out).
`/` redirects to the role home. Unknown route → 404 page (title, "Back to home" button). Wrong role → 403 page (same layout).

## Login
Route `/login`.
Centered card 400px on `background`; above it the logo and product name.
- Fields: Email, Password (with show/hide eye button).
- Primary button "Sign in" full width. Enter submits.
- Errors: inline field validation (required, email format); wrong credentials → danger text above the button; rate limit → "Too many attempts, try again in a minute".
- Below the card: "Demo accounts" with four ghost chips (Student, Teacher, Advisor, Dean); a click fills email and password.
- Bottom right corner: language switcher and theme toggle.
- Authenticated users are redirected to the role home.

## Profile
Route `/profile`, all roles.
- Card "Account": avatar, full name, email, role, group and student number (students). Read-only.
- Card "Preferences": Language select, Theme select. Saved immediately (language also via `PATCH /me`), toast "Saved".
- Card "Password": Current password, New password (hint: at least 8 characters), Repeat new password; button "Change password". Errors inline; success toast and cleared form.

## Student
### Student dashboard
Route `/student`.
- Page title "Hello, {firstName}" + caption with group and current semester.
- **Risk banner** (only MEDIUM or HIGH): tinted card with risk icon, "Risk of academic problems: {level}", reasons as a bullet list in plain words, button "Ask the assistant" (opens `/assistant` with a prefilled question).
- **Stat grid** (4 StatCards, clickable): GPA (sub-line: semester GPA) → grades; Attendance % (sub-line: current semester) → attendance; Rating place "5 of 20" with a small mode label → rating; Achievement points (sub-line: "{n} pending") → achievements.
- **GPA trend** card: line chart by semester. Empty: "Appears after the first completed semester".
- **Current grades** card: compact table (Subject, RK1, RK2, Exam, Total, Letter), link "All grades".
- **Upcoming events** card: 3 nearest events (title, type badge, dates, deadline), link "All events".
- **Recent achievements** card: last 3 with status badge, button "Add achievement".

### Student grades
Route `/student/grades`.
- Header: title, semester select (default current).
- Summary row: Semester GPA, Credits.
- Table: Subject (name + code caption), Credits, Teacher, RK1, RK2, Exam, Total, Letter, Points. Missing values `—`. Total below 50 in `danger`. Sort by subject.
- Empty: "No subjects in this semester".

### Student attendance
Route `/student/attendance`.
- Header: title, semester select.
- StatCard: overall rate with a thin progress bar; color by thresholds from the API risk reasons (warning below 80, danger below 70).
- Table: Subject, Present, Late, Absent, Excused, Rate (mini progress bar + %).

### Student rating
Route `/student/rating`.
- Header: title; segmented control "GPA only | GPA + achievements"; segmented control "Group | Course".
- "My position" card: place, score, gap to the next place.
- Table: #, Student, Group (scope course only), GPA, Points, Score. The caller's row highlighted with `muted` background and a "You" badge; places 1–3 get a subtle medal icon. Other students' rows are plain text (not links).
- Caption under the table explains the formula of the selected mode.

### Student achievements
Route `/student/achievements`.
- Header: title, primary button "Add achievement".
- Filter row: status tabs (All, Pending, Approved, Rejected) with counts; type select.
- Summary: total points (approved only).
- List of cards (one per row): type icon and label, title, date, level badge, status badge, points (approved), for hackathons the project name and a GitHub link icon. Card click → detail. Kebab menu on PENDING and REJECTED: Edit, Delete (confirm dialog).
- REJECTED cards show the advisor's comment in a danger-tinted line.
- Empty: "No achievements yet" + "Add achievement".

### Achievement form
Routes `/student/achievements/new`, `/student/achievements/:id/edit`.
Single column, max-width 640px. Sections:
1. **Basics**: Type (select with 5 types, required), Title (required, ≤120), Date (date picker, not in the future, required), Level (select: Participant, Finalist, Prize place, Winner; required), Description (textarea, ≤1000).
2. **Hackathon project** (only type Hackathon): Team name (required), Team members (tag input; Enter adds; at least 1), Project name (required), Project description (≤1000), GitHub URL (must be a `https://github.com/` URL), Demo URL (https).
3. **Proof**: file dropzone (pdf, png, jpg; ≤5 MB) with upload progress, file name and remove button after upload. Optional link to a catalog event (select, searchable) — prefilled when coming from the events page; choosing an event prefills title, type and date if empty.
Footer: "Cancel" (secondary, back) and "Submit for review" (primary). Edit mode: "Save changes"; editing a REJECTED item shows a note that it will be sent for review again.
After submit: redirect to the list, toast "Sent to your advisor".

### Achievement detail
Route `/student/achievements/:id`.
- Header: back link, title, status badge; actions Edit and Delete while PENDING or REJECTED.
- Card with fields in a two-column definition list: type, date, level, points (approved), description, event link.
- Hackathon card: team, members as chips, project, description, buttons "GitHub" and "Demo" (open in a new tab).
- Proof card: file name with View button.
- Review card (after review): decision, reviewer name, date, comment.

### Student events
Route `/student/events`.
- Header: title; tabs Upcoming, Past; type select; search input.
- Grid of cards (3 columns ≥1024): type badge, title, organizer, dates, city or "Online", registration deadline (warning color when ≤7 days left), tags as chips, buttons "Open site" (secondary, new tab, only with url) and "I took part" (ghost; → achievement form prefilled with the event).
- Empty: "No events found".

## Assistant
Route `/assistant`, roles STUDENT and TEACHER.
Two columns: sessions list (280px) and chat.
- **Sessions**: button "New chat"; list items (title, relative date), active highlighted; kebab → Delete (confirm). Below 1024px the list is a drawer opened by a history button.
- **Chat, empty state**: assistant icon, "Ask about your studies", 4 suggestion chips by role.
  - Student: "How can I raise my GPA?", "Am I at risk?", "Which hackathons suit me?", "How do I move up in the rating?"
  - Teacher: "Who is at risk in my groups?", "Summary of attendance in my subjects", "Which upcoming events can I recommend?"
- **Messages**: user bubbles right (`muted`), assistant left without a bubble, markdown rendered (lists, bold, links, tables). While tools run, a caption line "Looking at your data…". Streaming text appears incrementally. Under each assistant message a caption with the model name and a copy button.
- **Composer**: auto-growing textarea (max 6 lines), placeholder, counter near the limit (2000), Send button (primary icon button; Enter sends, Shift+Enter newline). While streaming, Send becomes Stop.
- **Errors**: inline message with Retry: "The assistant is unavailable right now" (`ai_unavailable`), "Message limit reached, try later" (`rate_limited`).
- Caption under the composer: "Answers are based on your data in SPS and may contain mistakes."

## Teacher
### Teacher dashboard
Route `/teacher`.
- Title, semester select.
- Stat grid: Offerings, Students, Average total, At risk.
- "My subjects" cards grid: subject name, group, student count, average total, at-risk count badge; click → offering page.
- "Students at risk" card: table (Student, Group, Risk badge, Reasons), max 10 rows.

### Offering
Route `/teacher/offerings/:id`.
Header: back link, subject name, group and semester caption. Tabs:
- **Gradebook**: table (Student, RK1, RK2, Exam, Total, Letter). RK1, RK2, Exam are inline number inputs (0–100, integers; arrow keys and Tab move between cells; invalid values get a danger border). Total and Letter update after save. Sticky footer bar appears when there are unsaved changes: "{n} unsaved changes", Discard (secondary), Save (primary). Leaving with unsaved changes asks for confirmation.
- **Attendance**: date picker (default today, not in the future), button "Mark all present"; table (Student, status as a 4-option segmented control: Present, Late, Absent, Excused); Save button; caption with the count per status.
- **Students**: table (Student, Attendance %, Total, Risk badge). Read-only.

## Advisor
### Advisor dashboard
Route `/advisor`.
- Title with the group name.
- Stat grid: Students, Average GPA, Attendance, Pending reviews (click → reviews).
- "Risk in the group" card: stacked horizontal bar (low, medium, high) with counts.
- "Needs attention" card: students with MEDIUM or HIGH risk (Student, Risk badge, Reasons), row click → student page.
- "Waiting for review" card: 5 oldest pending achievements (student, title, type, date), link "All reviews".

### Advisor students
Route `/advisor/students`.
- Filters: search by name or number, risk select.
- Table: Student (name + number), GPA, Attendance, Risk badge, Points. Sortable by GPA, attendance, points. Row click → `/advisor/students/:id`.

### Student page
Routes `/advisor/students/:id`, `/dean/students/:id`.
Read-only view of one student:
- Header: back link, avatar, name, group, student number, risk badge.
- Stat grid: GPA, Attendance, Rating place, Points.
- Risk reasons card (MEDIUM or HIGH).
- Tabs: Grades (current semester table as on the student grades page), GPA trend (chart), Attendance (table), Achievements (list with status badges; card click opens a read-only detail dialog).

### Reviews
Route `/advisor/reviews`.
- Tabs: Pending (count), Approved, Rejected.
- Table: Student, Title, Type, Level, Date, Submitted. Row click opens the **review dialog** (560px):
  - all achievement fields, hackathon block, proof file with View button;
  - Level select (prefilled with the student's value, editable) and a line "Points to be awarded: {n}" that follows the level;
  - Comment textarea (required for Reject);
  - footer: Cancel, Reject (destructive), Approve (primary).
  - After a decision: toast, row leaves the Pending tab, counters update.
- Empty Pending: "Everything is reviewed".

### Advisor rating
Route `/advisor/rating`.
Same table as the student rating for the advisor's group, with the mode control; no "You" row; rows link to the student page.

## Dean
### Dean analytics
Route `/dean`.
- Title, semester select.
- Stat grid: Students, Average GPA, Attendance, At risk (MEDIUM + HIGH).
- "Groups" card: table (Group, Course, Students, Avg GPA, Attendance, Risk split as a mini stacked bar, Points). Sortable. Row click → students list filtered by the group.
- Row of two cards: "Grade distribution" (bar chart by letter) and "Achievements by type" (bar chart).
- "Top students" card: 5 rows (place, name, group, GPA, points, score) in mode GPA + achievements.

### Dean students
Route `/dean/students`.
- Filters: search, group select, risk select. Filters live in the URL query.
- Table: Student, Group, GPA, Attendance, Risk badge, Points; pagination 20. Row click → `/dean/students/:id`.

### Dean events
Route `/dean/events`.
- Header: title, primary button "Add event".
- Tabs Upcoming, Past; search.
- Table: Title, Type, Dates, Deadline, Format (Online or city), kebab (Edit, Delete with confirm).
- **Event dialog** (560px): Type (select), Title (required, ≤160), Organizer (required), Description (textarea), Start date and End date (end ≥ start), Registration deadline (≤ start date), Online switch (hides City when on), City, URL (https), Tags (tag input, ≤8). Footer: Cancel, Save.

## Full version (stages F-A…F-F)
### Navigation additions
DEAN gets a section "Administration": Users, Structure, Schedule, Import, Settings, Risk model. STUDENT and TEACHER get Schedule. Topbar: notification bell for all roles.

### Dean users
Filters role, search, status. Table: Name, Email, Role, Group, Status, kebab (Edit, Reset password, Deactivate/Activate with confirm). Create/edit dialog; reset shows the new password once with a copy button.

### Dean structure
Tabs Groups, Subjects, Semesters (current switch), Offerings (filters semester and group). A 409 on delete shows a toast naming the blocking children.

### Dean settings
Tabs Weights, Risk, Rating, Grade scale, Points, Assistant (provider status, default provider) and a Risk-method select (RULES/ML). One Save per tab, inline errors from the API.

### Dean import
Stepper: Kind → Template download → Upload → Preview (errors highlighted per row) → Commit (disabled while errors exist) → Result (credentials download).

### Dean risk model
Metric cards ML vs Rules, ROC chart, coefficient bars, 3×3 agreement matrix, disagreements table.

### Dean schedule
Week grid editor per group or teacher; overlap error inline.

### Schedule (student, teacher)
Week grid with today highlighted; a list below 768 px; empty state.

### Notifications
Bell with unread badge (poll every 60 s), popover with the last 10, "Mark all read", link to the `/notifications` page.

### Student events: recommended
"Recommended for you" strip, ≤ 5 cards with matched tags; hidden when empty.

### Assistant composer
Model select: "Auto" plus the list from `/ai/models`.

### Downloads
`DownloadMenu` (PDF/Excel) on student grades, achievements, the staff student page, advisor dashboard and the dean group row; items depend on role.
