# API contract

Base `/api/v1`. JSON, camelCase fields. Auth via cookie `sps_session`.

## Conventions
- Errors: `{"error":{"code":"validation","message":"...","fields":{"email":"required"}}}`. Codes and statuses: `validation` 422, `unauthorized` 401, `forbidden` 403, `not_found` 404, `conflict` 409, `rate_limited` 429, `internal` 500. `message` is for logs; the SPA shows text by `code` and field codes (`required`, `invalid`, `too_long`, `out_of_range`).
- Lists: `{"items":[...],"total":n}`; paging `?page=1&limit=20` (max 100).
- Dates `YYYY-MM-DD`, timestamps RFC 3339 UTC. IDs are UUID strings.
- Enum values exactly as in `data-model.md#enums`.

## Shared types
```
User        {id,email,fullName,role,locale, group?:{id,name}, studentNumber?}
Risk        {level:"LOW"|"MEDIUM"|"HIGH", score:int, reasons:string[], method:"RULES"|"ML", probability?:number}   (method and probability: stage F-C)
GradeRow    {offeringId,subject:{code,name,credits},teacherName,rk1?,rk2?,exam?,total?,letter?,points?}
RatingRow   {rank,studentId,fullName,groupName,gpa,points,score,isMe}
Achievement {id,studentId,studentName?,type,title,date,level,description?,file?:{id,name,url},eventId?,status,points,
             reviewComment?,reviewedAt?,reviewerName?,hackathon?:{teamName,teamMembers[],projectName,projectDescription?,githubUrl?,demoUrl?},createdAt}
Event       {id,type,title,description,organizer,startDate,endDate,registrationDeadline?,url?,tags[],isOnline,city?}
```

## Endpoints
### Auth
Any authenticated role unless noted.
| Method | Path | Notes |
|---|---|---|
| POST | /auth/login | public. `{email,password}` → `{user}`; 401 `unauthorized` on bad credentials |
| POST | /auth/logout | clears cookie, 204 |
| GET | /me | `{user}` |
| PATCH | /me | `{locale}` |
| POST | /me/password | `{currentPassword,newPassword}` (new 8–72 bytes), 204; wrong current password → 422 `fields.currentPassword=invalid`; 5 attempts per minute per user → 429 |
| GET | /semesters | `{items:[{id,name,startDate,endDate,isCurrent}]}` newest first |
| GET | /health | public. `{status:"ok",db:"ok"}` |

### Student
Role STUDENT; always the caller's own data.
| Method | Path | Response |
|---|---|---|
| GET | /student/summary | `{gpa,semesterGpa?,creditsEarned,attendanceRate?,rank:{gpa:{place,of},gpaPlus:{place,of}},risk:Risk,achievements:{approved,pending,points}}` `gpa` is `null` until a semester is completed; `semesterGpa` is the current semester's (absent until it has completed offerings); `attendanceRate` is the percentage used for risk (current semester, all-time when it has no records); numbers are rounded to 2 decimals; ranks are within the student's group. |
| GET | /student/grades?semesterId | `{items:GradeRow[],semesterGpa?}`; default current semester |
| GET | /student/gpa-trend | `{items:[{semesterId,name,gpa}]}` completed semesters, oldest first |
| GET | /student/attendance?semesterId | `{rate?,items:[{offeringId,subjectName,present,late,absent,excused,rate?}]}` |
| GET | /student/rating?mode=gpa\|gpa_plus&scope=group\|course | `{items:RatingRow[],me:RatingRow}` |

### Achievements
| Method | Path | Roles | Notes |
|---|---|---|---|
| GET | /achievements?status&type | STUDENT | own list, newest first |
| POST | /achievements | STUDENT | body: Achievement input; `hackathon` required when type=HACKATHON; status PENDING |
| GET | /achievements/{id} | STUDENT own; ADVISOR own group; DEAN | |
| PATCH | /achievements/{id} | STUDENT own | full body (same as POST, replaces the fields); only while PENDING or REJECTED; a REJECTED one returns to PENDING; 409 if APPROVED, also when the approval lands while the edit is being saved |
| DELETE | /achievements/{id} | STUDENT own | only while PENDING or REJECTED; 409 if APPROVED |
| POST | /uploads | STUDENT | multipart `file` → `{id,name,url}`; 422 on type or size; 429 after 20 uploads an hour or 200 files per student |
| GET | /uploads/{id} | owner; ADVISOR own group; DEAN | file stream |
| GET | /advisor/reviews?status=PENDING | ADVISOR | `{items,total,points}`: achievements of own group; default PENDING, oldest first; `points` is the achievement_points table `{type:{level:points}}` for the review dialog |
| POST | /achievements/{id}/review | ADVISOR own group | `{decision:"APPROVE"\|"REJECT",level?,comment?}`; comment required on REJECT (`level` is ignored for a rejection); APPROVE sets points from the table (advisor may correct `level`); 409 if not PENDING |

### Events
| Method | Path | Roles | Notes |
|---|---|---|---|
| GET | /events?type&when=upcoming\|past\|all&q | any | default upcoming, by startDate asc |
| GET | /events/{id} | any | |
| POST / PATCH / DELETE | /events, /events/{id} | DEAN | PATCH takes the full body; validation: endDate ≥ startDate, registrationDeadline ≤ startDate, https url, ≤ 8 tags |

### Teacher
Role TEACHER; only offerings where teacher_id = caller.
| Method | Path | Response / body |
|---|---|---|
| GET | /teacher/offerings?semesterId | `{items:[{id,subject:{code,name,credits},groupName,studentCount,avgTotal?,atRiskCount}]}` |
| GET | /teacher/offerings/{id} | `{offering:{id,subject:{code,name,credits},groupName,semesterId,semesterName,startDate,endDate},students:[{studentId,fullName,rk1?,rk2?,exam?,total?,letter?,attendanceRate?,risk:Risk}]}` |
| PUT | /teacher/offerings/{id}/grades | `{items:[{studentId,kind,score\|null}]}` upsert; null deletes; 0–100 |
| GET | /teacher/offerings/{id}/attendance?date | `{date,startDate,endDate,items:[{studentId,fullName,status?}]}` (`date` defaults to today clamped into the semester; `startDate`/`endDate` are the semester's) |
| PUT | /teacher/offerings/{id}/attendance | `{date,items:[{studentId,status}]}` upsert; date not in the future |
| GET | /teacher/at-risk | `{items:[{studentId,fullName,groupName,risk:Risk}]}` students of own offerings, MEDIUM and HIGH |

### Advisor
Role ADVISOR; only own group.
| Method | Path | Response |
|---|---|---|
| GET | /advisor/overview | `{group:{id,name,course},studentCount,avgGpa,attendanceRate?,risk:{low,medium,high},pendingReviews}` |
| GET | /advisor/students?risk&q | `{items:[{studentId,fullName,studentNumber,gpa,attendanceRate?,risk:Risk,points}],total}` |
| GET | /advisor/rating?mode=gpa\|gpa_plus | `{items:RatingRow[]}`: own group ranked on the server (weights from settings); `isMe` is always false; no `scope` |

### Staff
| Method | Path | Roles | Response |
|---|---|---|---|
| GET | /students/{id} | ADVISOR own group; DEAN | `{user,summary,grades:GradeRow[],gpaTrend,attendance,achievements:Achievement[]}` (current semester grades) |

### Dean
Role DEAN.
| Method | Path | Response |
|---|---|---|
| GET | /dean/analytics?semesterId | `{totals:{students,avgGpa,attendanceRate?,atRisk},groups:[{id,name,course,students,avgGpa,attendanceRate?,risk:{low,medium,high},points}],gradeDistribution:[{letter,count}],achievementsByType:[{type,count}],topStudents:RatingRow[5]}` |
| GET | /dean/students?groupId&risk&q&page&limit | `{items:[{studentId,fullName,groupName,gpa,attendanceRate?,risk:Risk,points}],total}` |
| GET | /dean/groups | `{items:[{id,name,course,advisorId,advisorName,students}]}` |

### AI
Roles STUDENT, TEACHER.
| Method | Path | Notes |
|---|---|---|
| GET | /ai/sessions | own sessions, newest first: `{items:[{id,title,updatedAt}]}` |
| POST | /ai/sessions | `{}` → `{id,title}`; `title` is empty until the first message names the session (first 60 characters of it); 20 new sessions per user per hour (429) |
| GET | /ai/sessions/{id} | `{id,title,messages:[{id,role,content,createdAt,model?}]}` (roles user and assistant only) |
| DELETE | /ai/sessions/{id} | 204 |
| POST | /ai/sessions/{id}/messages | `{content}` (1–2000 chars) → `text/event-stream`: `event: delta {"text"}`, `event: tool {"name"}`, `event: done {"messageId","provider","model"}`, `event: error {"code"}` (`ai_unavailable`, `rate_limited`). Validation (422) and a foreign session (404) answer as ordinary JSON before the stream starts; once the stream is open, failures are `error` events (the HTTP status is 200). The reply language is the user's saved `locale`. |

## Access
Summary matrix; the RBAC test encodes it.
| Area | STUDENT | TEACHER | ADVISOR | DEAN |
|---|---|---|---|---|
| /student/* | own | 403 | 403 | 403 |
| /achievements (write) | own | 403 | 403 | 403 |
| /achievements/{id} (read) | own | 403 | own group | all |
| review | 403 | 403 | own group | 403 |
| /events read | yes | yes | yes | yes |
| /events write | 403 | 403 | 403 | yes |
| /teacher/* | 403 | own offerings | 403 | 403 |
| /advisor/* | 403 | 403 | own group | 403 |
| /students/{id} | 403 | 403 | own group | all |
| /dean/* | 403 | 403 | 403 | yes |
| /ai/* | own sessions | own sessions | 403 | 403 |
| /ai/models | yes | yes | 403 | 403 |
| /reports/transcript, /reports/portfolio | own | 403 | own group | all |
| /reports/group | 403 | 403 | own group | all |
| /schedule/me | own group | own offerings | 403 | 403 |
| /notifications/* | own | own | own | own |
| /student/events/recommended | own | 403 | 403 | 403 |
Foreign resource inside an allowed area (another student's achievement, another teacher's offering, another group's student) → 404.

## Full version (stages F-A…F-F, `tasks/stage-F*.md`)
Added after the MVP. Every route gets a row in the access matrix above and in `rbac_*_test.go`.

### Dean administration (F-B)
| Method | Path | Notes |
|---|---|---|
| GET, POST | /dean/users | list `?role&q&isActive&page&limit`; create `{email,fullName,role,groupId?,studentNumber?}` → `{user,password}` (password shown once) |
| PATCH | /dean/users/{id} | `{fullName,email,isActive,groupId?,studentNumber?}`; the role cannot change; the dean cannot deactivate self |
| POST | /dean/users/{id}/password | → `{password}` (shown once) |
| POST, PATCH, DELETE | /dean/groups, /dean/subjects, /dean/semesters, /dean/offerings | DELETE answers 409 while children exist, with `error.blockers` (counts by kind, e.g. `{"students":12}`); offerings: teacher must be TEACHER, unique (subject, group, semester) → 409; exactly one current semester |
| GET | /dean/offerings | `?semesterId&groupId` → `{items:[{id,subject{id,code,name},group,teacher,semester,grades,attendance}]}`; body of POST/PATCH `{subjectId,groupId,teacherId,semesterId}`; DELETE blockers `grades`, `attendance` |
| GET | /dean/subjects | `{items:[{id,code,name,credits,offerings}]}` |
| — | bodies | group `{name,course,advisorId?}` (the faculty is the only one; advisor must have role ADVISOR); subject `{code,name,credits}`; semester `{name,startDate,endDate,isCurrent}` (`isCurrent:true` switches the current one in one transaction; the current semester cannot be un-flagged or deleted: 422 / 409 `blockers.current`) |
| GET | /dean/settings | `{settings:{key:value},gradeScale:[{min,max,letter,points}],achievementPoints:[{type,level,points}]}` |
| PUT | /dean/settings/{key} | body `{value:{…}}` (`risk_method`: `{value:"RULES"|"ML"}`) → `{key,value}`; value validated by the same code as reading (weights sum to 1, thresholds 0…100) → 422 on error |
| PUT | /dean/grade-scale, /dean/achievement-points | body `{items:[…]}` → `{items}`; scale must be contiguous 0–100; all points cells sent; points already granted stay unchanged |

### Intelligence (F-C)
| Method | Path | Notes |
|---|---|---|
| GET | /dean/risk-model | `{method,cutoffs:{medium,high},threshold,cvAuc,bias,coefficients:[{feature,weight}],data:{source,trainSeed,testSeed,trainN,testN,positiveRate,cohort},metrics:{ml,rules}}`; each metrics object `{n,positives,auc,aucCi:{low,high},prAuc,brier,threshold,precision,recall,f1,confusion:{TP,FP,TN,FN},roc:[{fpr,tpr}]}` (rules have no Brier). Numbers come from the independent synthetic test cohort. |
| GET | /dean/risk-compare | `{levels:[LOW,MEDIUM,HIGH],matrix[rules][ml],total,agree,disagreements:[{studentId,fullName,groupName,rules:{level,score},ml:{level,probability}}]}` over all students now, whatever `risk_method` is; ≤ 50 rows, two levels apart first |
| GET | /student/events/recommended | `{items:[{event,score,matched[]}]}` (≤ `recommend.limit`) |
| GET | /ai/models | `{items:[{provider,model}]}` of configured providers |
| POST | /ai/sessions/{id}/messages | optional `provider` in the body: that provider goes first, the rest of the chain follows |
| GET | /dean/ai/status | `{items:[{provider,model,configured,lastOkAt?,lastError?,okLastHour,failLastHour}]}` from in-memory counters |

### Data in and out (F-D)
| Method | Path | Notes |
|---|---|---|
| GET | /dean/import/{students\|grades\|attendance}/template | xlsx template |
| POST | /dean/import/{kind}?dryRun= | multipart field `file`, ≤ 2 MB, ≤ 5000 rows → `{dryRun,rows,created,updated,unchanged,errors:[{row,column,code}],credentials?:[{email,fullName,password}]}`; `row` is the Excel row (header = 1); a commit with errors → 422 with the same body and nothing written; a commit is one transaction. Columns by header, any order. students: `email, full_name, group, student_number` (existing student email = update); grades: `student_number, subject_code, semester, kind, score`; attendance: `student_number, subject_code, semester, date, status`. Codes: `required`, `invalid`, `unknown`, `duplicate`, `conflict`, `out_of_range`, `no_offering`, `ambiguous`, `missing_column`, `too_many_new_accounts` (> 1000 new students). `too_long` also marks a name or a student number over the length limit. File problems are ordinary 422 `file: invalid\|required\|too_long\|too_many_rows`; `dryRun` must be `true` or `false` (anything else is 422 `dryRun: invalid`, an empty value commits). A file that is not a zip, has too many entries or expands over 32 MB is `file: invalid`. At most 2 imports run at once (429 `rate_limited`); a concurrent change during a commit (taken email or number, removed row, deadlock) is 409 and nothing is written. The import renames an existing student but never changes `is_active`. |
| GET | /reports/transcript?studentId&format=pdf\|xlsx | transcript; labels follow the caller's saved language; staff must pass `studentId` (422 otherwise), a student may omit it |
| GET | /reports/portfolio?studentId | pdf of approved achievements |
| GET | /reports/group/{id}?semesterId&format=pdf\|xlsx | group report; `semesterId` (default: the current semester) selects only the semester GPA column, the other columns (cumulative GPA, attendance, risk, points) are as of today; a deactivated student stays in the group like everywhere else |

### Engagement (F-E)
| Method | Path | Notes |
|---|---|---|
| GET | /dean/schedule?groupId\|teacherId&semesterId | `{items:[{id,offeringId,subject{id,code,name},group,teacher,weekday,startsAt,endsAt,room}]}` of the current semester (or `semesterId`) |
| POST, PATCH, DELETE | /dean/schedule[/{id}] | `{offeringId,weekday 1..6,startsAt,endsAt,room?}`; `startsAt`/`endsAt` are `HH:MM`, `endsAt` after `startsAt`; an overlap in the same semester of the group, the teacher or the room (compared without case) → 409 with `blockers:{group?,teacher?,room?}`; touching slots do not overlap; slots go with their offering |
| GET | /schedule/me?weekStart | `{weekStart (Monday),items:[slot + date]}` of the current semester; student: group's slots (without `group`); teacher: own offerings |
| GET | /notifications?unread=true&page&limit | own notices `{items:[{id,kind,payload,readAt?,createdAt}],total}` |
| GET | /notifications/unread-count | `{count}` |
| POST | /notifications/{id}/read, /notifications/read-all | 204; foreign id → 404 |
