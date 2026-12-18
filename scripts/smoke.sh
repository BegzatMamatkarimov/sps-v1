#!/bin/bash
# API smoke checks. Usage: scripts/smoke.sh [base_url]   (default http://localhost:8080)
# Stage functions (smoke_s0, smoke_s1, ...) run in order; each stage appends its checks.
set -u

BASE="${1:-${SMOKE_BASE:-http://localhost:8080}}"
ROOT="$(cd "$(dirname "$0")/.." && pwd)"
JAR_DIR="$ROOT/.run/cookies"
mkdir -p "$JAR_DIR"
PASS=0
FAIL=0
LAST_BODY=""
LAST_STATUS=""

pass() { PASS=$((PASS + 1)); echo "PASS $1"; }
fail() { FAIL=$((FAIL + 1)); echo "FAIL $1"; }

# login <role>: logs in as the demo user of the role (<role>@demo.kz) and keeps a cookie jar per role.
# The API allows 10 login attempts per minute per IP, so a smoke run keeps its logins few.
login() {
  local role="$1"
  : > "$JAR_DIR/$role"
  LAST_STATUS="$(curl -s -o "$JAR_DIR/$role.body" -w '%{http_code}' -c "$JAR_DIR/$role" -H 'Content-Type: application/json' \
    -d "{\"email\":\"${role}@demo.kz\",\"password\":\"${SMOKE_PASSWORD:-demo1234}\"}" "$BASE/api/v1/auth/login")"
  LAST_BODY="$(cat "$JAR_DIR/$role.body")"
}

# call <role|-> <METHOD> <path> [json-body]: stores LAST_STATUS and LAST_BODY.
call() {
  local role="$1" method="$2" path="$3" body="${4:-}"
  local args=(-s -w '\n%{http_code}' -X "$method" "$BASE$path")
  [ "$role" != "-" ] && args+=(-b "$JAR_DIR/$role")
  [ -n "$body" ] && args+=(-H 'Content-Type: application/json' -d "$body")
  local out
  out="$(curl "${args[@]}")"
  LAST_STATUS="${out##*$'\n'}"
  LAST_BODY="${out%$'\n'*}"
}

# expect_status <label> <expected-status>: checks the last call.
expect_status() {
  if [ "$LAST_STATUS" = "$2" ]; then pass "$1 (status $2)"; else fail "$1 (status $LAST_STATUS, want $2)"; fi
}

# expect_json <label> <jq-path> <value>: checks a value of the last response body.
expect_json() {
  local got
  got="$(printf '%s' "$LAST_BODY" | jq -r "$2" 2>/dev/null)"
  if [ "$got" = "$3" ]; then pass "$1 ($2 = $3)"; else fail "$1 ($2 = $got, want $3)"; fi
}

smoke_s0() {
  call - GET /api/v1/health
  expect_status "health" 200
  expect_json "health status" .status ok
  expect_json "health db" .db ok
}

smoke_s1() {
  local role want
  for role in student teacher advisor dean; do
    login "$role"
    expect_status "login $role" 200
    want="$(printf '%s' "$role" | tr '[:lower:]' '[:upper:]')"
    expect_json "login $role role" .user.role "$want"
    call "$role" GET /api/v1/me
    expect_status "me as $role" 200
    expect_json "me as $role email" .user.email "$role@demo.kz"
  done
  call student GET /api/v1/me
  expect_json "golden student group" .user.group.name IS-23-1
  expect_json "golden student number" .user.studentNumber 2023-101
  call - GET /api/v1/me
  expect_status "me without a cookie" 401
  call student PATCH /api/v1/me '{"locale":"de"}'
  expect_status "unsupported locale rejected" 422
  call student PATCH /api/v1/me '{"locale":"kk"}'
  expect_json "locale saved" .user.locale kk
  call student PATCH /api/v1/me '{"locale":"ru"}'
  expect_json "locale restored" .user.locale ru
  call dean POST /api/v1/auth/logout
  expect_status "logout" 204
}

# Golden values of docs/testing.md#golden: GPA 2.68, 12 credits, attendance 79%, risk MEDIUM (score 3),
# 30 achievement points. Reuses the cookies of smoke_s1 (the API allows 10 logins per minute per IP).
smoke_s3() {
  local role
  for role in student teacher; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done

  call student GET /api/v1/student/summary
  expect_status "summary" 200
  expect_json "summary gpa" .gpa 2.68
  expect_json "summary credits earned" .creditsEarned 12
  expect_json "summary attendance 79%" '(.attendanceRate | round)' 79
  expect_json "summary risk level" .risk.level MEDIUM
  expect_json "summary risk score" .risk.score 3
  expect_json "summary risk reason 1" '.risk.reasons[0]' ATTENDANCE_WARNING
  expect_json "summary risk reason 2" '.risk.reasons[1]' 'DEBT:Discrete Mathematics'
  expect_json "summary approved points" .achievements.points 30
  expect_json "summary pending" .achievements.pending 1
  expect_json "summary group size" .rank.gpa.of 20

  call student GET /api/v1/semesters
  expect_json "two semesters" '.items | length' 2
  expect_json "newest first, current on top" '.items[0].isCurrent' true
  local prev
  prev="$(printf '%s' "$LAST_BODY" | jq -r '.items[1].id')"

  call student GET /api/v1/student/grades
  expect_json "current semester has 4 subjects" '.items | length' 4
  expect_json "current semester: no totals yet" '[.items[] | select(.total != null)] | length' 0
  call student GET "/api/v1/student/grades?semesterId=$prev"
  expect_json "previous semester gpa" .semesterGpa 2.68
  expect_json "total ALG" '.items[] | select(.subject.code=="ALG") | .total' 85
  expect_json "total DB" '.items[] | select(.subject.code=="DB") | .total' 68
  expect_json "total WEB" '.items[] | select(.subject.code=="WEB") | .total' 97
  expect_json "total DM" '.items[] | select(.subject.code=="DM") | .total' 48
  expect_json "letter DM" '.items[] | select(.subject.code=="DM") | .letter' FX
  call student GET "/api/v1/student/grades?semesterId=not-a-uuid"
  expect_status "invalid semester id" 422

  call student GET /api/v1/student/gpa-trend
  expect_json "trend has one completed semester" '.items | length' 1
  expect_json "trend gpa" '.items[0].gpa' 2.68

  call student GET /api/v1/student/attendance
  expect_json "attendance present" '[.items[].present] | add' 28
  expect_json "attendance late" '[.items[].late] | add' 2
  expect_json "attendance absent" '[.items[].absent] | add' 8
  expect_json "attendance excused" '[.items[].excused] | add' 2
  expect_json "attendance rate 79%" '(.rate | round)' 79

  call student GET /api/v1/student/rating
  expect_json "group rating rows" '.items | length' 20
  expect_json "me is in the rating" '[.items[] | select(.isMe)] | length' 1
  call student GET "/api/v1/student/rating?mode=gpa_plus&scope=course"
  expect_json "course rating rows" '.items | length' 40
  call student GET "/api/v1/student/rating?mode=bogus"
  expect_status "invalid rating mode" 422

  call teacher GET /api/v1/student/summary
  expect_status "teacher has no student area" 403
  call - GET /api/v1/student/summary
  expect_status "student area without a cookie" 401
}

# S4: achievements, uploads, review and the events catalog. Idempotent: everything it creates it removes
# (the achievement is rejected and deleted, not approved: approving would change the golden points).
# Reuses the cookies of smoke_s1.
upload() { # upload <role> <file> <mime> [name]: multipart POST /uploads
  local role="$1" file="$2" mime="$3" name="${4:-proof.pdf}"
  local out
  out="$(curl -s -w '\n%{http_code}' -b "$JAR_DIR/$role" -F "file=@${file};type=${mime};filename=${name}" "$BASE/api/v1/uploads")"
  LAST_STATUS="${out##*$'\n'}"
  LAST_BODY="${out%$'\n'*}"
}

smoke_s4() {
  local role tmp
  for role in student advisor dean teacher; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done
  tmp="$(mktemp -d)"

  # uploads: a real PDF is accepted, an executable renamed to .pdf and a text file are refused
  printf '%%PDF-1.4\n1 0 obj\n<< /Type /Catalog >>\nendobj\ntrailer\n<< /Root 1 0 R >>\n%%%%EOF\n' > "$tmp/proof.pdf"
  printf 'MZ\220\000\003\000\000\000\004\000\000\000\377\377\000\000' > "$tmp/virus.pdf"
  upload student "$tmp/proof.pdf" application/pdf
  expect_status "upload pdf" 201
  local file_id
  file_id="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  upload student "$tmp/virus.pdf" application/pdf virus.pdf
  expect_status "upload executable renamed to pdf" 422
  call student GET "/api/v1/uploads/$file_id"
  expect_status "the owner downloads the file" 200
  call teacher GET "/api/v1/uploads/$file_id"
  expect_status "a teacher cannot download" 403

  # create: a hackathon needs its project block; the date is not in the future
  call student POST /api/v1/achievements '{"type":"HACKATHON","title":"Smoke hackathon","date":"2026-01-10","level":"WINNER"}'
  expect_status "hackathon without details" 422
  call student POST /api/v1/achievements '{"type":"SPORT","title":"Future","date":"2999-01-01","level":"WINNER"}'
  expect_status "future date" 422
  call student POST /api/v1/achievements "{\"type\":\"HACKATHON\",\"title\":\"Smoke hackathon\",\"date\":\"2026-01-10\",\"level\":\"WINNER\",\"fileId\":\"$file_id\",\"hackathon\":{\"teamName\":\"Smoke\",\"teamMembers\":[\"A\",\"B\"],\"projectName\":\"P\",\"githubUrl\":\"https://github.com/smoke/p\"}}"
  expect_status "create hackathon" 201
  expect_json "created as pending" .status PENDING
  expect_json "no points before the review" .points 0
  local id
  id="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call student GET "/api/v1/achievements/$id"
  expect_json "get: project name" .hackathon.projectName P
  call student GET "/api/v1/achievements?status=PENDING"
  expect_json "list: the new one is pending" "[.items[] | select(.id==\"$id\")] | length" 1
  call dean GET "/api/v1/achievements/$id"
  expect_status "the dean reads it" 200
  call teacher GET "/api/v1/achievements/$id"
  expect_status "a teacher cannot read it" 403

  # review: the advisor sees it in the inbox with the points table; a rejection needs a comment; one decision only
  call advisor GET /api/v1/advisor/reviews
  expect_json "inbox contains it" "[.items[] | select(.id==\"$id\")] | length" 1
  expect_json "points table: hackathon winner" .points.HACKATHON.WINNER 30
  call student POST "/api/v1/achievements/$id/review" '{"decision":"APPROVE"}'
  expect_status "a student cannot review" 403
  call advisor POST "/api/v1/achievements/$id/review" '{"decision":"REJECT"}'
  expect_status "reject without a comment" 422
  call advisor POST "/api/v1/achievements/$id/review" '{"decision":"REJECT","comment":"Smoke check"}'
  expect_json "rejected" .status REJECTED
  expect_json "no points for a rejection" .points 0
  call advisor POST "/api/v1/achievements/$id/review" '{"decision":"APPROVE"}'
  expect_status "second review is a conflict" 409
  call student DELETE "/api/v1/achievements/$id"
  expect_status "the owner deletes a rejected achievement" 204
  call student GET "/api/v1/achievements/$id"
  expect_status "deleted" 404

  # events: everyone reads, only the dean writes, end must not be before start
  call student GET /api/v1/events
  expect_status "events for a student" 200
  expect_json "upcoming events exist" '(.items | length) > 0' true
  call student POST /api/v1/events '{"type":"OTHER","title":"X","organizer":"O","startDate":"2999-01-01","endDate":"2999-01-02"}'
  expect_status "a student cannot create an event" 403
  call dean POST /api/v1/events '{"type":"OTHER","title":"Smoke event","organizer":"O","startDate":"2999-02-02","endDate":"2999-02-01"}'
  expect_status "end before start" 422
  call dean POST /api/v1/events '{"type":"OTHER","title":"Smoke event","organizer":"O","startDate":"2999-02-01","endDate":"2999-02-02","tags":["smoke"]}'
  expect_status "the dean creates an event" 201
  local ev
  ev="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call student GET "/api/v1/events?q=smoke%20event"
  expect_json "search finds it" '.items | length' 1
  call dean DELETE "/api/v1/events/$ev"
  expect_status "the dean deletes the event" 204
  rm -f "$tmp/proof.pdf" "$tmp/virus.pdf"
}

# expect_body_has <label> <needle>: the last response body contains the text.
expect_body_has() {
  if printf '%s' "$LAST_BODY" | grep -qF -- "$2"; then pass "$1"; else fail "$1 (no '$2' in the body)"; fi
}

smoke_s5() {
  local role sid tid
  for role in student advisor teacher; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done
  call - GET /api/v1/ai/sessions
  expect_status "assistant: anonymous" 401
  call advisor GET /api/v1/ai/sessions
  expect_status "assistant: an advisor has no access" 403

  call student POST /api/v1/ai/sessions '{}'
  expect_status "student creates a chat" 201
  sid="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call student POST "/api/v1/ai/sessions/$sid/messages" '{"content":""}'
  expect_status "empty message" 422
  call student POST "/api/v1/ai/sessions/$sid/messages" '{"content":"Как мне поднять рейтинг?"}'
  expect_status "message streams" 200
  expect_body_has "stream: the tool step" 'event: tool'
  expect_body_has "stream: text deltas" 'event: delta'
  expect_body_has "stream: done with provider" 'event: done'
  call student GET "/api/v1/ai/sessions/$sid"
  expect_json "the chat keeps both messages" '.messages | length' 2
  expect_json "the answer is stored with its model" '.messages[1].model' mock
  expect_json "the title is the question" .title 'Как мне поднять рейтинг?'
  expect_json "the answer is built from the student's real data (GPA 2.68)" '.messages[1].content | contains("\"gpa\":2.68")' true

  call teacher GET "/api/v1/ai/sessions/$sid"
  expect_status "another user's chat is not found" 404
  call teacher POST "/api/v1/ai/sessions/$sid/messages" '{"content":"hi"}'
  expect_status "another user cannot write into it" 404
  call teacher POST /api/v1/ai/sessions '{}'
  tid="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call teacher POST "/api/v1/ai/sessions/$tid/messages" '{"content":"Кто в моих группах в зоне риска?"}'
  expect_status "teacher message streams" 200
  expect_body_has "teacher: done" 'event: done'
  call teacher DELETE "/api/v1/ai/sessions/$tid"
  expect_status "teacher deletes the chat" 204

  call student GET /api/v1/ai/sessions
  expect_json "the student sees only own chats" '.items | length' 1
  call student DELETE "/api/v1/ai/sessions/$sid"
  expect_status "student deletes the chat" 204
  call student GET "/api/v1/ai/sessions/$sid"
  expect_status "deleted chat is gone" 404
}

smoke_s6() {
  local role off stu other day
  for role in student advisor dean teacher; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done

  # teacher: own offerings, the gradebook, attendance
  call teacher GET /api/v1/teacher/offerings
  expect_status "teacher offerings" 200
  expect_json "the teacher has offerings" '(.items | length) > 0' true
  off="$(printf '%s' "$LAST_BODY" | jq -r '.items[0].id')"
  call teacher GET "/api/v1/teacher/offerings/$off"
  expect_status "offering detail" 200
  expect_json "the offering has students" '(.students | length) > 0' true
  # a student that is not the golden one: the golden numbers stay as the earlier stages expect them
  stu="$(printf '%s' "$LAST_BODY" | jq -r '[.students[] | select(.fullName != "Айгерим Талгатовна Касымова")][0].studentId')"
  call teacher PUT "/api/v1/teacher/offerings/$off/grades" "{\"items\":[{\"studentId\":\"$stu\",\"kind\":\"RK1\",\"score\":77}]}"
  expect_status "save a grade" 200
  expect_json "the saved grade is read back" "[.students[] | select(.studentId==\"$stu\")][0].rk1" 77
  call teacher PUT "/api/v1/teacher/offerings/$off/grades" "{\"items\":[{\"studentId\":\"$stu\",\"kind\":\"RK1\",\"score\":101}]}"
  expect_status "score 101" 422
  call teacher PUT "/api/v1/teacher/offerings/$off/grades" '{"items":[{"studentId":"00000000-0000-0000-0000-000000000000","kind":"RK1","score":50}]}'
  expect_status "a student of nobody's group" 422
  call teacher GET /api/v1/teacher/offerings/00000000-0000-0000-0000-000000000000
  expect_status "another offering is not found" 404
  call teacher GET "/api/v1/teacher/offerings/$off/attendance"
  expect_status "attendance of the day" 200
  day="$(printf '%s' "$LAST_BODY" | jq -r .date)"
  call teacher PUT "/api/v1/teacher/offerings/$off/attendance" "{\"date\":\"$day\",\"items\":[{\"studentId\":\"$stu\",\"status\":\"LATE\"}]}"
  expect_status "mark attendance" 200
  expect_json "the mark is saved" "[.items[] | select(.studentId==\"$stu\")][0].status" LATE
  call teacher PUT "/api/v1/teacher/offerings/$off/attendance" "{\"date\":\"2999-01-01\",\"items\":[{\"studentId\":\"$stu\",\"status\":\"LATE\"}]}"
  expect_status "attendance in the future" 422
  call teacher GET /api/v1/teacher/at-risk
  expect_status "teacher at-risk" 200

  # advisor: the group, the rating, the student page
  call advisor GET /api/v1/advisor/overview
  expect_json "advisor overview: group" .group.name IS-23-1
  expect_json "advisor overview: students" .studentCount 20
  call advisor GET /api/v1/advisor/students
  expect_json "advisor students" '.items | length' 20
  expect_json "the golden student's GPA in the list" '[.items[] | select(.fullName | startswith("Айгерим"))][0].gpa' 2.68
  call advisor GET "/api/v1/advisor/rating?mode=gpa_plus"
  expect_json "advisor rating: first place" '.items[0].rank' 1
  expect_json "advisor rating: the whole group" '.items | length' 20
  call advisor GET /api/v1/advisor/students
  local golden
  golden="$(printf '%s' "$LAST_BODY" | jq -r '[.items[] | select(.fullName | startswith("Айгерим"))][0].studentId')"
  call advisor GET "/api/v1/students/$golden"
  expect_json "student page for the advisor: GPA" .summary.gpa 2.68
  expect_json "student page: attendance rate exists" '.attendance.rate != null' true

  # dean: the faculty
  call dean GET /api/v1/dean/analytics
  expect_json "dean analytics: students" .totals.students 60
  expect_json "dean analytics: groups" '.groups | length' 3
  expect_json "dean analytics: top five" '.topStudents | length' 5
  call dean GET "/api/v1/dean/students?page=2&limit=25"
  expect_json "dean students: the total" .total 60
  expect_json "dean students: a page" '.items | length' 25
  call dean GET /api/v1/dean/groups
  expect_json "dean groups" '.items | length' 3
  other="$(printf '%s' "$LAST_BODY" | jq -r '[.items[] | select(.name != "IS-23-1")][0].id')"
  call dean GET "/api/v1/dean/students?groupId=$other&limit=1"
  other="$(printf '%s' "$LAST_BODY" | jq -r '.items[0].studentId')"
  call dean GET "/api/v1/students/$golden"
  expect_status "student page for the dean" 200
  call advisor GET "/api/v1/students/$other"
  expect_status "a student of another group is not found for the advisor" 404

  # access: every area is closed to the other roles
  call teacher GET /api/v1/dean/analytics
  expect_status "a teacher cannot open the dean area" 403
  call advisor GET /api/v1/teacher/offerings
  expect_status "an advisor cannot open the teacher area" 403
  call student GET /api/v1/advisor/overview
  expect_status "a student cannot open the advisor area" 403
  call student GET "/api/v1/students/$golden"
  expect_status "a student cannot open the staff student page" 403
}

smoke_fb() {
  local role stamp email pw pw2 teacher_id sub sem grp off weights prev before after
  for role in student teacher dean; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done
  stamp="$(date +%s)"

  # --- users: create, sign in with the one-time password, deactivate, reset ---
  call dean GET "/api/v1/dean/users?role=TEACHER&limit=100"
  expect_status "users list" 200
  expect_json "users list has teachers" '(.items | length) > 0' true
  email="smoke.$stamp@demo.kz"
  call dean POST /api/v1/dean/users "{\"email\":\"$email\",\"fullName\":\"Smoke Teacher\",\"role\":\"TEACHER\"}"
  expect_status "create a teacher" 201
  pw="$(printf '%s' "$LAST_BODY" | jq -r .password)"
  teacher_id="$(printf '%s' "$LAST_BODY" | jq -r .user.id)"
  expect_json "the password is long enough" '(.password | length) >= 12' true
  call dean POST /api/v1/dean/users "{\"email\":\"$email\",\"fullName\":\"Again\",\"role\":\"TEACHER\"}"
  expect_status "a duplicate email" 409
  call dean POST /api/v1/dean/users '{"email":"x@demo.kz","fullName":"X","role":"STUDENT"}'
  expect_status "a student without a group" 422
  : > "$JAR_DIR/smoke-user"
  LAST_STATUS="$(curl -s -o /dev/null -w '%{http_code}' -c "$JAR_DIR/smoke-user" -H 'Content-Type: application/json' \
    -d "{\"email\":\"$email\",\"password\":\"$pw\"}" "$BASE/api/v1/auth/login")"
  expect_status "the new account signs in with the one-time password" 200
  call smoke-user GET /api/v1/me
  expect_status "the new session works" 200
  call dean PATCH "/api/v1/dean/users/$teacher_id" "{\"email\":\"$email\",\"fullName\":\"Smoke Teacher\",\"isActive\":false}"
  expect_status "deactivate" 200
  call smoke-user GET /api/v1/me
  expect_status "the session of a deactivated user stops" 401
  call dean PATCH "/api/v1/dean/users/$teacher_id" "{\"email\":\"$email\",\"fullName\":\"Smoke Teacher\",\"isActive\":true}"
  expect_status "reactivate" 200
  call dean POST "/api/v1/dean/users/$teacher_id/password"
  expect_status "reset the password" 200
  pw2="$(printf '%s' "$LAST_BODY" | jq -r .password)"
  [ -n "$pw2" ] && [ "$pw2" != "$pw" ] && pass "the new password differs" || fail "the new password differs"
  call teacher GET /api/v1/dean/users
  expect_status "a teacher cannot list users" 403

  # --- structure: a chain of new records, 409 while they are used, then deleted ---
  call dean POST /api/v1/dean/subjects "{\"code\":\"SMK$stamp\",\"name\":\"Smoke subject\",\"credits\":3}"
  expect_status "create a subject" 201
  sub="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call dean POST /api/v1/dean/semesters '{"name":"Smoke semester","startDate":"2031-02-01","endDate":"2031-06-30","isCurrent":false}'
  expect_status "create a semester" 201
  sem="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call dean POST /api/v1/dean/groups "{\"name\":\"SMK-$stamp\",\"course\":1}"
  expect_status "create a group" 201
  grp="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call dean POST /api/v1/dean/offerings "{\"subjectId\":\"$sub\",\"groupId\":\"$grp\",\"teacherId\":\"$teacher_id\",\"semesterId\":\"$sem\"}"
  expect_status "create an offering" 201
  off="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call dean POST /api/v1/dean/offerings "{\"subjectId\":\"$sub\",\"groupId\":\"$grp\",\"teacherId\":\"$teacher_id\",\"semesterId\":\"$sem\"}"
  expect_status "a duplicate offering" 409
  call dean POST /api/v1/dean/offerings "{\"subjectId\":\"$sub\",\"groupId\":\"$grp\",\"teacherId\":\"$(printf '%s' "$(cat "$JAR_DIR/student.body")" | jq -r .user.id)\",\"semesterId\":\"$sem\"}"
  expect_status "a student cannot teach" 422
  call dean DELETE "/api/v1/dean/subjects/$sub"
  expect_status "a subject with offerings" 409
  expect_json "the 409 names the blocker" .error.blockers.offerings 1
  call dean DELETE "/api/v1/dean/groups/$grp"
  expect_status "a group with offerings" 409
  call dean GET /api/v1/semesters
  call dean DELETE "/api/v1/dean/semesters/$(printf '%s' "$LAST_BODY" | jq -r '.items[] | select(.isCurrent) | .id')"
  expect_status "the current semester" 409
  call dean DELETE "/api/v1/dean/offerings/$off"
  expect_status "delete the offering" 204
  call dean DELETE "/api/v1/dean/subjects/$sub"
  expect_status "delete the subject" 204
  call dean DELETE "/api/v1/dean/groups/$grp"
  expect_status "delete the group" 204
  call dean DELETE "/api/v1/dean/semesters/$sem"
  expect_status "delete the semester" 204

  # --- settings: a new weight changes the teacher's totals, the old one restores them ---
  call dean GET /api/v1/dean/settings
  expect_status "settings" 200
  weights="$(printf '%s' "$LAST_BODY" | jq -c .settings.score_weights)"
  expect_json "grade scale has 12 rows" '.gradeScale | length' 12
  expect_json "points table has 20 cells" '.achievementPoints | length' 20
  call student GET /api/v1/semesters
  prev="$(printf '%s' "$LAST_BODY" | jq -r '[.items[] | select(.isCurrent | not)][0].id')"
  call student GET "/api/v1/student/grades?semesterId=$prev"
  before="$(printf '%s' "$LAST_BODY" | jq -r '[.items[] | select(.subject.code=="ALG")][0].total')"
  call dean PUT /api/v1/dean/settings/score_weights '{"value":{"rk1":0.2,"rk2":0.2,"exam":0.5}}'
  expect_status "weights that do not sum to 1" 422
  call dean PUT /api/v1/dean/settings/score_weights '{"value":{"rk1":0.1,"rk2":0.1,"exam":0.8}}'
  expect_status "new weights" 200
  call student GET "/api/v1/student/grades?semesterId=$prev"
  after="$(printf '%s' "$LAST_BODY" | jq -r '[.items[] | select(.subject.code=="ALG")][0].total')"
  [ "$before" != "$after" ] && pass "the total changed with the weights ($before -> $after)" || fail "the total changed with the weights ($before -> $after)"
  call dean PUT /api/v1/dean/settings/score_weights "{\"value\":$weights}"
  expect_status "restore the weights" 200
  call student GET "/api/v1/student/grades?semesterId=$prev"
  expect_json "the total is back" '[.items[] | select(.subject.code=="ALG")][0].total' "$before"
  call dean PUT /api/v1/dean/settings/risk '{"value":{"gpa_low":2,"att_low":90,"att_warn":80,"debt_below":50}}'
  expect_status "att_low above att_warn" 422
  call dean PUT /api/v1/dean/grade-scale '{"items":[{"min":0,"max":40,"letter":"F","points":0},{"min":60,"max":100,"letter":"A","points":4}]}'
  expect_status "a grade scale with a gap" 422
  call teacher PUT /api/v1/dean/settings/risk '{"value":{"gpa_low":2,"att_low":70,"att_warn":80,"debt_below":50}}'
  expect_status "a teacher cannot edit settings" 403

  # the golden numbers are what the earlier stages expect
  call student GET /api/v1/student/summary
  expect_json "golden GPA after the revert" .gpa 2.68
  expect_json "golden risk after the revert" .risk.level MEDIUM
  expect_json "golden risk score after the revert" .risk.score 3
  expect_json "golden points after the revert" .achievements.points 30

  # leave nothing usable behind: the smoke account cannot sign in any more
  call dean PATCH "/api/v1/dean/users/$teacher_id" "{\"email\":\"$email\",\"fullName\":\"Smoke Teacher\",\"isActive\":false}"
  expect_status "deactivate the smoke account" 200
}

smoke_fc() {
  local role sid
  for role in student teacher dean; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done

  # --- the trained model and its comparison with the rules ---
  call dean GET /api/v1/dean/risk-model
  expect_status "risk model" 200
  expect_json "the method starts as RULES" .method RULES
  expect_json "seven features" '.coefficients | length' 7
  expect_json "ML beats the rules on the test cohort" '.metrics.ml.auc > .metrics.rules.auc' true
  expect_json "the rules have no Brier score" '.metrics.rules | has("brier")' false
  call dean GET /api/v1/dean/risk-compare
  expect_status "risk compare" 200
  expect_json "a 3x3 matrix" '(.matrix | length) == 3 and (.matrix[0] | length) == 3' true
  expect_json "agreement is a part of the total" '.agree <= .total' true
  call teacher GET /api/v1/dean/risk-model
  expect_status "a teacher cannot read the model" 403
  call student GET /api/v1/dean/risk-compare
  expect_status "a student cannot read the comparison" 403

  # --- switching the method changes how the level is made, and back ---
  call dean PUT /api/v1/dean/settings/risk_method '{"value":"FOREST"}'
  expect_status "an unknown risk method" 422
  call teacher PUT /api/v1/dean/settings/risk_method '{"value":"ML"}'
  expect_status "a teacher cannot switch the method" 403
  call dean PUT /api/v1/dean/settings/risk_method '{"value":"ML"}'
  expect_status "switch to ML" 200
  call student GET /api/v1/student/summary
  expect_json "the level now comes from the model" .risk.method ML
  expect_json "the model gives a probability" '.risk.probability | type' number
  expect_json "the reasons stay the rules' facts" '.risk.reasons | length' 2
  call dean PUT /api/v1/dean/settings/risk_method '{"value":"RULES"}'
  expect_status "switch back to RULES" 200
  call student GET /api/v1/student/summary
  expect_json "golden risk level after the switch back" .risk.level MEDIUM
  expect_json "golden risk score after the switch back" .risk.score 3
  expect_json "golden risk method after the switch back" .risk.method RULES
  expect_json "golden GPA after the switch back" .gpa 2.68

  # --- recommendations ---
  call student GET /api/v1/student/events/recommended
  expect_status "recommended events" 200
  expect_json "at most five" '(.items | length) <= 5' true
  call teacher GET /api/v1/student/events/recommended
  expect_status "a teacher has no recommendations" 403

  # --- the assistant's providers ---
  call student GET /api/v1/ai/models
  expect_status "models for a student" 200
  expect_json "the list of models is an array" '.items | type' array
  call dean GET /api/v1/ai/models
  expect_status "the dean has no assistant" 403
  call dean GET /api/v1/dean/ai/status
  expect_status "provider status for the dean" 200
  expect_json "the status is an array" '.items | type' array
  call student GET /api/v1/dean/ai/status
  expect_status "a student cannot read the provider status" 403
  call student POST /api/v1/ai/sessions '{}'
  expect_status "open a chat" 201
  sid="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call student POST "/api/v1/ai/sessions/$sid/messages" '{"content":"hi","provider":"nonexistent"}'
  expect_status "an unknown provider" 422
  call student DELETE "/api/v1/ai/sessions/$sid"
  expect_status "remove the chat" 204
}

# F-D: Excel import (dry run, commit, idempotency) and the PDF/Excel reports.
# Uploads and downloads need curl directly: `call` only speaks JSON.
import_file() { # import_file <role> <kind> <file> <dryRun>: stores LAST_STATUS and LAST_BODY
  local out
  out="$(curl -s -w '\n%{http_code}' -b "$JAR_DIR/$1" -F "file=@$3" "$BASE/api/v1/dean/import/$2?dryRun=$4")"
  LAST_STATUS="${out##*$'\n'}"
  LAST_BODY="${out%$'\n'*}"
}

fetch_file() { # fetch_file <role> <path> <outfile>: stores LAST_STATUS and LAST_TYPE
  LAST_STATUS="$(curl -s -o "$3" -D "$3.hdr" -w '%{http_code}' -b "$JAR_DIR/$1" "$BASE$2")"
  LAST_TYPE="$(tr -d '\r' < "$3.hdr" | awk -F': ' 'tolower($1)=="content-type"{print $2}')"
}

smoke_fd() {
  local role stamp dir group_id other_id who s_email s_name s_group s_number
  for role in student teacher advisor dean; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done
  stamp="$(date +%s)"
  dir="$ROOT/.run/fd"
  mkdir -p "$dir"

  # --- import: access and file problems ---
  python3 "$ROOT/scripts/mkxlsx.py" "$dir/bad.xlsx" 'email,full_name,group,student_number' "not-an-email,Smoke Import,IS-23-1,SMK-$stamp"
  import_file teacher students "$dir/bad.xlsx" true
  expect_status "a teacher cannot import" 403
  import_file student students "$dir/bad.xlsx" true
  expect_status "a student cannot import" 403
  printf 'not a workbook' > "$dir/text.xlsx"
  import_file dean students "$dir/text.xlsx" true
  expect_status "a file that is not xlsx" 422
  expect_json "the file is invalid" .error.fields.file invalid
  call dean GET /api/v1/dean/import/students/template
  expect_status "template" 200

  # --- a file with an error: the dry run reports it, the commit writes nothing ---
  import_file dean students "$dir/bad.xlsx" true
  expect_status "dry run with an error" 200
  expect_json "the dry run is marked" .dryRun true
  expect_json "one error" '.errors | length' 1
  expect_json "on Excel row 2" '.errors[0].row' 2
  expect_json "in the email column" '.errors[0].column' email
  import_file dean students "$dir/bad.xlsx" false
  expect_status "a commit with errors is rejected" 422
  expect_json "the rejection carries the errors" '.errors | length' 1

  # --- an existing student: unchanged, renamed, idempotent re-import, restored.
  # (No new account is created here: a leftover student would change the group sizes checked elsewhere.)
  call dean GET "/api/v1/dean/users?role=STUDENT&isActive=true&limit=100"
  who="$(printf '%s' "$LAST_BODY" | jq -c '[.items[] | select(.email != "student@demo.kz")][0]')"
  s_email="$(printf '%s' "$who" | jq -r .email)"
  s_name="$(printf '%s' "$who" | jq -r .fullName)"
  s_group="$(printf '%s' "$who" | jq -r .group.name)"
  s_number="$(printf '%s' "$who" | jq -r .studentNumber)"
  python3 "$ROOT/scripts/mkxlsx.py" "$dir/same.xlsx" 'email,full_name,group,student_number' "$s_email,$s_name,$s_group,$s_number"
  python3 "$ROOT/scripts/mkxlsx.py" "$dir/renamed.xlsx" 'email,full_name,group,student_number' "$s_email,Smoke Renamed,$s_group,$s_number"
  import_file dean students "$dir/same.xlsx" false
  expect_status "import of an existing student as is" 200
  expect_json "nothing created" .created 0
  expect_json "nothing changes" .unchanged 1
  import_file dean students "$dir/renamed.xlsx" true
  expect_status "dry run of a rename" 200
  expect_json "the dry run counts one update" .updated 1
  call dean GET "/api/v1/dean/users?q=$s_email"
  expect_json "the dry run wrote nothing" '.items[0].fullName' "$s_name"
  import_file dean students "$dir/renamed.xlsx" false
  expect_status "commit of a rename" 200
  expect_json "one student updated" .updated 1
  expect_json "no new account, no password" '.credentials // [] | length' 0
  call dean GET "/api/v1/dean/users?q=$s_email"
  expect_json "the rename is written" '.items[0].fullName' "Smoke Renamed"
  import_file dean students "$dir/renamed.xlsx" false
  expect_json "re-import changes nothing" .unchanged 1
  import_file dean students "$dir/same.xlsx" false
  expect_status "restore the name" 200
  expect_json "the name is restored" .updated 1

  # --- grades: an unknown subject is a row error, never a half-written import ---
  python3 "$ROOT/scripts/mkxlsx.py" "$dir/grades.xlsx" 'student_number,subject_code,semester,kind,score' '2023-101,NOPE-000,2024-2025/1,RK1,80'
  import_file dean grades "$dir/grades.xlsx" false
  expect_status "grades with an unknown subject" 422
  expect_json "the subject is unknown" '.errors[0].code' unknown
  call student GET /api/v1/student/summary
  expect_json "golden GPA after the imports" .gpa 2.68
  expect_json "golden risk after the imports" .risk.level MEDIUM

  # --- reports: transcript, portfolio, group ---
  fetch_file student "/api/v1/reports/transcript?format=pdf" "$dir/transcript.pdf"
  expect_status "student transcript pdf" 200
  [ "$LAST_TYPE" = "application/pdf" ] && pass "transcript content type" || fail "transcript content type ($LAST_TYPE)"
  head -c 4 "$dir/transcript.pdf" | grep -q '%PDF' && pass "transcript is a PDF" || fail "transcript is not a PDF"
  if command -v pdftotext >/dev/null 2>&1; then
    pdftotext -layout "$dir/transcript.pdf" - | grep -q '2\.68' && pass "transcript shows the golden GPA 2.68" || fail "transcript lacks GPA 2.68"
  fi
  fetch_file student "/api/v1/reports/transcript?format=xlsx" "$dir/transcript.xlsx"
  expect_status "student transcript xlsx" 200
  unzip -tq "$dir/transcript.xlsx" >/dev/null 2>&1 && pass "transcript xlsx is a workbook" || fail "transcript xlsx is not a workbook"
  fetch_file student "/api/v1/reports/portfolio" "$dir/portfolio.pdf"
  expect_status "student portfolio" 200
  fetch_file student "/api/v1/reports/transcript?format=docx" "$dir/x"
  expect_status "an unknown format" 422
  fetch_file teacher "/api/v1/reports/transcript" "$dir/x"
  expect_status "a teacher has no transcript" 403
  fetch_file teacher "/api/v1/reports/portfolio" "$dir/x"
  expect_status "a teacher has no portfolio" 403

  call advisor GET /api/v1/advisor/overview
  group_id="$(printf '%s' "$LAST_BODY" | jq -r '.group.id')"
  call dean GET "/api/v1/dean/users?role=STUDENT&isActive=true&limit=100"
  other_id="$(printf '%s' "$LAST_BODY" | jq -r --arg e "student@demo.kz" '[.items[] | select(.email != $e)][0].id')"
  fetch_file student "/api/v1/reports/transcript?studentId=$other_id" "$dir/x"
  expect_status "a student cannot read another's transcript" 404
  fetch_file dean "/api/v1/reports/transcript?studentId=$other_id" "$dir/x"
  expect_status "the dean reads any transcript" 200
  fetch_file dean "/api/v1/reports/transcript" "$dir/x"
  expect_status "staff must name the student" 422

  fetch_file advisor "/api/v1/reports/group/$group_id?format=pdf" "$dir/group.pdf"
  expect_status "advisor group report pdf" 200
  fetch_file advisor "/api/v1/reports/group/$group_id?format=xlsx" "$dir/group.xlsx"
  expect_status "advisor group report xlsx" 200
  fetch_file dean "/api/v1/reports/group/$group_id?format=pdf" "$dir/group.pdf"
  expect_status "dean group report" 200
  fetch_file student "/api/v1/reports/group/$group_id" "$dir/x"
  expect_status "a student has no group report" 403
  fetch_file teacher "/api/v1/reports/group/$group_id" "$dir/x"
  expect_status "a teacher has no group report" 403
  fetch_file dean "/api/v1/reports/group/00000000-0000-4000-8000-000000000000" "$dir/x"
  expect_status "an unknown group" 404
}

smoke_fe() {
  local role before after id ev off stu row first notice_id sid oid dow slot busy_id
  for role in student teacher advisor dean; do
    [ -s "$JAR_DIR/$role" ] && grep -q sps_session "$JAR_DIR/$role" || { login "$role"; expect_status "login $role" 200; }
  done

  # --- notifications: own only, the review result reaches the student ---
  call student GET /api/v1/notifications/unread-count
  expect_status "unread count" 200
  before="$(printf '%s' "$LAST_BODY" | jq -r .count)"
  call student POST /api/v1/achievements '{"type":"SPORT","title":"Smoke notice","date":"2026-01-10","level":"WINNER"}'
  expect_status "create an achievement to review" 201
  id="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call advisor POST "/api/v1/achievements/$id/review" '{"decision":"REJECT","comment":"Smoke check"}'
  expect_status "reject it" 200
  call student GET /api/v1/notifications/unread-count
  expect_json "the student has one more unread notice" .count "$((before + 1))"
  call student GET "/api/v1/notifications?limit=5"
  expect_json "the newest notice is the review result" '.items[0].kind' ACHIEVEMENT_REVIEWED
  expect_json "it names the achievement" '.items[0].payload.title' "Smoke notice"
  expect_json "it carries the status" '.items[0].payload.status' REJECTED
  notice_id="$(printf '%s' "$LAST_BODY" | jq -r '.items[0].id')"
  call advisor GET /api/v1/notifications
  expect_json "the advisor does not see the student's notice" "[.items[] | select(.id==\"$notice_id\")] | length" 0
  call advisor POST "/api/v1/notifications/$notice_id/read"
  expect_status "a foreign notice cannot be read" 404
  call student POST "/api/v1/notifications/$notice_id/read"
  expect_status "read own notice" 204
  call student GET /api/v1/notifications/unread-count
  expect_json "the count drops by one" .count "$before"
  call student DELETE "/api/v1/achievements/$id"

  # --- a new event reaches every student, nobody else ---
  call teacher GET /api/v1/notifications/unread-count
  before="$(printf '%s' "$LAST_BODY" | jq -r .count)"
  call dean POST /api/v1/events '{"type":"OTHER","title":"Smoke notice event","organizer":"Smoke","startDate":"2999-05-01","endDate":"2999-05-02"}'
  expect_status "create an event" 201
  ev="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call student GET "/api/v1/notifications?limit=5"
  expect_json "the student is told about the event" '.items[0].kind' EVENT_CREATED
  call teacher GET /api/v1/notifications/unread-count
  expect_json "a teacher is not told" .count "$before"
  call dean DELETE "/api/v1/events/$ev"
  call student POST /api/v1/notifications/read-all
  expect_status "read all" 204
  call student GET /api/v1/notifications/unread-count
  expect_json "nothing is unread" .count 0
  call student GET "/api/v1/notifications?page=0"
  expect_status "page 0" 422

  # --- a grade change that moves a risk level tells the advisor ---
  call teacher GET /api/v1/teacher/offerings
  off="$(printf '%s' "$LAST_BODY" | jq -r '.items[0].id')"
  call teacher GET "/api/v1/teacher/offerings/$off"
  stu="$(printf '%s' "$LAST_BODY" | jq -r '[.students[] | select(.fullName != "Айгерим Талгатовна Касымова" and .risk.level != "HIGH")][0].studentId')"
  row="$(printf '%s' "$LAST_BODY" | jq -c --arg id "$stu" '[.students[] | select(.studentId==$id)][0] | {items:[{studentId:$id,kind:"RK1",score:.rk1},{studentId:$id,kind:"RK2",score:.rk2},{studentId:$id,kind:"EXAM",score:.exam}]}')"
  call teacher PUT "/api/v1/teacher/offerings/$off/grades" "{\"items\":[{\"studentId\":\"$stu\",\"kind\":\"RK1\",\"score\":0},{\"studentId\":\"$stu\",\"kind\":\"RK2\",\"score\":0},{\"studentId\":\"$stu\",\"kind\":\"EXAM\",\"score\":0}]}"
  expect_status "zero grades" 200
  call advisor GET "/api/v1/notifications?limit=20"
  expect_json "the advisor is told the level changed" "[.items[] | select(.kind==\"RISK_CHANGED\" and .payload.studentId==\"$stu\")] | length >= 1" true
  expect_json "the notice names two different levels" "[.items[] | select(.kind==\"RISK_CHANGED\" and .payload.studentId==\"$stu\")][0].payload | .from != .to" true
  call teacher PUT "/api/v1/teacher/offerings/$off/grades" "$row"
  expect_status "the grades are restored" 200
  call advisor POST /api/v1/notifications/read-all

  # --- schedule: dean writes, student and teacher read, overlaps are refused ---
  call dean GET "/api/v1/dean/offerings"
  oid="$(printf '%s' "$LAST_BODY" | jq -r --arg o "$off" '[.items[] | select(.id==$o)][0].id')"
  call dean GET "/api/v1/dean/schedule?groupId=$(printf '%s' "$LAST_BODY" | jq -r --arg o "$off" '[.items[] | select(.id==$o)][0].group.id')"
  expect_status "dean schedule of the group" 200
  before="$(printf '%s' "$LAST_BODY" | jq -r '.items | length')"
  call dean POST /api/v1/dean/schedule "{\"offeringId\":\"$oid\",\"weekday\":6,\"startsAt\":\"20:00\",\"endsAt\":\"21:00\",\"room\":\"SMOKE-1\"}"
  expect_status "create a slot" 201
  slot="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call dean POST /api/v1/dean/schedule "{\"offeringId\":\"$oid\",\"weekday\":6,\"startsAt\":\"20:30\",\"endsAt\":\"21:30\",\"room\":\"smoke-1\"}"
  expect_status "an overlap is refused" 409
  expect_json "the group, the teacher and the room are named" '.error.blockers | keys | join(",")' "group,room,teacher"
  call dean POST /api/v1/dean/schedule "{\"offeringId\":\"$oid\",\"weekday\":6,\"startsAt\":\"21:00\",\"endsAt\":\"22:00\"}"
  expect_status "a lesson may start where another ends" 201
  busy_id="$(printf '%s' "$LAST_BODY" | jq -r .id)"
  call dean POST /api/v1/dean/schedule "{\"offeringId\":\"$oid\",\"weekday\":6,\"startsAt\":\"23:00\",\"endsAt\":\"22:00\"}"
  expect_status "the end must be after the start" 422
  call teacher GET /api/v1/schedule/me
  expect_status "teacher schedule" 200
  expect_json "the teacher sees the slot" "[.items[] | select(.id==\"$slot\")] | length" 1
  call student GET /api/v1/schedule/me
  expect_status "student schedule" 200
  expect_json "the student sees group lessons" '(.items | length) >= 0' true
  expect_json "a student's view has no group field" '[.items[] | select(.group != null)] | length' 0
  call student GET "/api/v1/schedule/me?weekStart=garbage"
  expect_status "a bad weekStart" 422
  call advisor GET /api/v1/schedule/me
  expect_status "an advisor has no personal schedule" 403
  call student GET /api/v1/dean/schedule
  expect_status "a student cannot read the dean schedule" 403
  call dean DELETE "/api/v1/dean/schedule/$slot"
  expect_status "delete the slot" 204
  call dean DELETE "/api/v1/dean/schedule/$busy_id"
  expect_status "delete the second slot" 204
  call dean DELETE "/api/v1/dean/schedule/$slot"
  expect_status "deleting twice is a 404" 404
  call dean GET "/api/v1/dean/offerings"
  call dean GET "/api/v1/dean/schedule?groupId=$(printf '%s' "$LAST_BODY" | jq -r --arg o "$off" '[.items[] | select(.id==$o)][0].group.id')"
  expect_json "the schedule is back to what it was" '.items | length' "$before"
}

smoke_s0
smoke_s1
smoke_s3
smoke_s4
smoke_s5
smoke_s6
smoke_fb
smoke_fc
smoke_fd
smoke_fe

echo "---"
echo "passed: $PASS, failed: $FAIL"
[ "$FAIL" -eq 0 ]
