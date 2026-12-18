package service

import (
	"context"
	"net/mail"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"sps/internal/auth"
	"sps/internal/store"
	"sps/internal/xlsx"
)

type groupInfo struct {
	id     string
	course int
}

// newStudent and changedStudent are the writes of a students file.
type newStudent struct {
	row                              int
	email, fullName, number, groupID string
	course                           int
}

type changedStudent struct {
	id, fullName, number, groupID string
}

// planStudents checks a students file: an email that exists as a student is updated (name, group, number),
// a new email creates a student with a one-time password. The email of a teacher, advisor or dean is a conflict.
func (s *Import) planStudents(ctx context.Context, tab xlsx.Table) (*importPlan, error) {
	groups, err := s.q.ImportGroups(ctx)
	if err != nil {
		return nil, err
	}
	byGroup := map[string]groupInfo{}
	for _, g := range groups {
		byGroup[strings.ToLower(g.Name)] = groupInfo{id: g.ID, course: int(g.Course)}
	}
	users, err := s.q.ImportUsers(ctx)
	if err != nil {
		return nil, err
	}
	byEmail := map[string]store.ImportUsersRow{}
	numberOwner := map[string]string{} // student number → user id
	for _, u := range users {
		byEmail[strings.ToLower(u.Email)] = u
		if u.StudentNumber != nil {
			numberOwner[*u.StudentNumber] = u.ID
		}
	}

	p := &importPlan{}
	var fresh []newStudent
	var changed []changedStudent
	seenEmail, seenNumber := map[string]int{}, map[string]int{}
	for _, row := range tab.Rows {
		n := row.N
		email := strings.ToLower(row.Cells["email"])
		name, groupName, number := row.Cells["full_name"], row.Cells["group"], row.Cells["student_number"]
		bad := false
		check := func(ok bool, col, code string) {
			if !ok {
				p.fail(n, col, code)
				bad = true
			}
		}
		check(email != "", "email", "required")
		if email != "" {
			_, err := mail.ParseAddress(email)
			check(err == nil && len(email) <= 254 && !strings.ContainsAny(email, " <>"), "email", "invalid")
		}
		check(name != "", "full_name", "required")
		check(len(name) <= 200, "full_name", "too_long")
		check(number != "", "student_number", "required")
		check(len(number) <= 40, "student_number", "too_long")
		g, groupOK := byGroup[strings.ToLower(groupName)]
		if groupName == "" {
			check(false, "group", "required")
		} else {
			check(groupOK, "group", "unknown")
		}
		if email != "" {
			if _, dup := seenEmail[email]; dup {
				check(false, "email", "duplicate")
			}
			seenEmail[email] = n
		}
		if number != "" {
			if _, dup := seenNumber[number]; dup {
				check(false, "student_number", "duplicate")
			}
			seenNumber[number] = n
		}
		if bad {
			continue
		}
		existing, found := byEmail[email]
		if found && existing.Role != store.UserRoleSTUDENT {
			p.fail(n, "email", "conflict")
			continue
		}
		if owner, taken := numberOwner[number]; taken && (!found || owner != existing.ID) {
			p.fail(n, "student_number", "conflict")
			continue
		}
		if !found {
			fresh = append(fresh, newStudent{row: n, email: email, fullName: name, number: number, groupID: g.id, course: g.course})
			continue
		}
		if existing.FullName == name && ptrStr(existing.GroupID) == g.id && ptrStr(existing.StudentNumber) == number {
			p.unchanged++
			continue
		}
		changed = append(changed, changedStudent{id: existing.ID, fullName: name, number: number, groupID: g.id})
	}
	if len(fresh) > MaxNewAccounts {
		p.fail(1, "email", "too_many_new_accounts")
	}
	p.created, p.updated = len(fresh), len(changed)

	var hashes []string
	var passwords []string
	p.prepare = func() ([]ImportCredential, error) {
		var err error
		passwords, hashes, err = hashAll(len(fresh))
		if err != nil {
			return nil, err
		}
		creds := make([]ImportCredential, len(fresh))
		for i, f := range fresh {
			creds[i] = ImportCredential{Email: f.email, FullName: f.fullName, Password: passwords[i]}
		}
		return creds, nil
	}
	p.apply = func(ctx context.Context, q *store.Queries, _ auth.Actor) error {
		// A fixed order keeps two concurrent imports from locking rows crosswise.
		sort.Slice(changed, func(i, j int) bool { return changed[i].id < changed[j].id })
		sort.Slice(fresh, func(i, j int) bool { return fresh[i].email < fresh[j].email })
		for _, c := range changed {
			if err := q.ImportRenameUser(ctx, store.ImportRenameUserParams{ID: c.id, FullName: c.fullName}); err != nil {
				return err
			}
			if _, err := q.AdminUpdateStudentProfile(ctx, store.AdminUpdateStudentProfileParams{UserID: c.id, GroupID: c.groupID, StudentNumber: c.number}); err != nil {
				return err
			}
		}
		year := time.Now().Year()
		for i, f := range fresh {
			id, err := q.AdminInsertUser(ctx, store.AdminInsertUserParams{Lower: f.email, PasswordHash: hashes[i], FullName: f.fullName, Role: store.UserRoleSTUDENT})
			if err != nil {
				return err
			}
			if err := q.AdminInsertStudentProfile(ctx, store.AdminInsertStudentProfileParams{
				UserID: id, GroupID: f.groupID, StudentNumber: f.number, EnrollmentYear: int32(year - (f.course - 1)),
			}); err != nil {
				return err
			}
		}
		return nil
	}
	return p, nil
}

// hashAll generates n one-time passwords and their bcrypt hashes, hashing in parallel.
func hashAll(n int) (passwords, hashes []string, err error) {
	passwords, hashes = make([]string, n), make([]string, n)
	for i := range passwords {
		if passwords[i], err = auth.GeneratePassword(); err != nil {
			return nil, nil, err
		}
	}
	var wg sync.WaitGroup
	var mu sync.Mutex
	jobs := make(chan int)
	for w := 0; w < runtime.NumCPU(); w++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for i := range jobs {
				h, e := auth.HashPasswordBulk(passwords[i])
				mu.Lock()
				if e != nil && err == nil {
					err = e
				}
				hashes[i] = h
				mu.Unlock()
			}
		}()
	}
	for i := 0; i < n; i++ {
		jobs <- i
	}
	close(jobs)
	wg.Wait()
	return passwords, hashes, err
}
