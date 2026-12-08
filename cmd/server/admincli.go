package main

// Admin commands for the server's own console (the `fleetwatch` helper runs them as the
// service user through `ops-server --env /etc/ops-server.env <command>`). They open the
// database next to the running server; SQLite's WAL mode and busy timeout make that safe.

import (
	"bufio"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"fleetwatch/internal/server/audit"
	"fleetwatch/internal/server/auth"
)

var adminCommands = map[string]func([]string) error{
	"create-admin":   createAdmin,
	"reset-password": resetPassword,
	"reset-2fa":      reset2FA,
	"unlock":         unlockMember,
	"users":          listUsers,
	"sessions":       listSessions,
	"logout-all":     logoutAll,
	"audit":          listAudit,
	"db-check":       dbCheck,
	"db-vacuum":      dbVacuum,
	"snapshot":       snapshot,
}

var (
	cliClient  = auth.Client{IP: "console", UserAgent: "ops-server console"}
	cliActor   = "server console"
	usernameRe = regexp.MustCompile(`^[A-Za-z0-9._-]{1,64}$`)
	envKeyRe   = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)
)

// loadEnvFile sets KEY=VALUE lines from path (systemd EnvironmentFile style: comments,
// blank lines, optional single or double quotes). Variables already set win.
func loadEnvFile(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		k, v, ok := strings.Cut(line, "=")
		k = strings.TrimSpace(k)
		if !ok || !envKeyRe.MatchString(k) {
			continue
		}
		v = strings.TrimSpace(v)
		if len(v) >= 2 && (v[0] == '\'' || v[0] == '"') && v[len(v)-1] == v[0] {
			v = v[1 : len(v)-1]
		}
		if _, set := os.LookupEnv(k); !set {
			os.Setenv(k, v)
		}
	}
	return sc.Err()
}

func dataDir() string { return env("OPS_DATA_DIR", "data") }

// openExisting opens the server's store, refusing to create an empty one somewhere else.
func openExisting() (*sql.DB, *auth.Service, error) {
	if _, err := os.Stat(filepath.Join(dataDir(), "ops.db")); err != nil {
		return nil, nil, fmt.Errorf("no database in %s (is OPS_DATA_DIR right?)", dataDir())
	}
	d, svc, _, err := openStore()
	return d, svc, err
}

func when(ms int64) string {
	if ms <= 0 {
		return "never"
	}
	return time.UnixMilli(ms).Format("2006-01-02 15:04")
}

// member finds a team member by username; "" or the owner's username means the owner.
func member(d *sql.DB, username string) (id string, owner bool, err error) {
	var ownerName string
	if err := d.QueryRow(`SELECT username FROM admin WHERE id = 1`).Scan(&ownerName); errors.Is(err, sql.ErrNoRows) {
		return "", false, errors.New("no owner account yet: run create-admin, or finish the setup wizard in the browser")
	} else if err != nil {
		return "", false, err
	}
	if username == "" || strings.EqualFold(username, ownerName) {
		return "", true, nil
	}
	err = d.QueryRow(`SELECT id FROM members WHERE username = ?`, username).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return "", false, fmt.Errorf("no user named %q (see: users)", username)
	}
	return id, false, err
}

func optionalUser(args []string, cmd string) (string, error) {
	if len(args) > 1 {
		return "", fmt.Errorf("usage: ops-server %s [USERNAME]", cmd)
	}
	if len(args) == 1 {
		return args[0], nil
	}
	return "", nil
}

func createAdmin(args []string) error {
	if len(args) != 1 || !usernameRe.MatchString(args[0]) {
		return errors.New("usage: ops-server create-admin USERNAME (letters, digits, . _ -)")
	}
	d, svc, _, err := openStore() // also on a fresh install that has not started yet
	if err != nil {
		return err
	}
	defer d.Close()
	if !svc.NeedsSetup() {
		return errors.New("an owner account already exists: use reset-password instead")
	}
	pw, err := readNewPassword()
	if err != nil {
		return err
	}
	h, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	if _, err := svc.EnsureAdmin(args[0], h); err != nil {
		return err
	}
	audit.Record(d, audit.Event{Action: "setup", OK: true, IP: cliClient.IP, UserAgent: cliClient.UserAgent, Target: args[0], Detail: "owner created from the console", Actor: cliActor})
	fmt.Fprintf(os.Stderr, "Owner account %q created. Sign in to the dashboard with it.\n", args[0])
	return nil
}

func resetPassword(args []string) error {
	user, err := optionalUser(args, "reset-password")
	if err != nil {
		return err
	}
	d, _, err := openExisting()
	if err != nil {
		return err
	}
	defer d.Close()
	id, owner, err := member(d, user)
	if err != nil {
		return err
	}
	pw, err := readNewPassword()
	if err != nil {
		return err
	}
	h, err := auth.HashPassword(pw)
	if err != nil {
		return err
	}
	if owner {
		_, err = d.Exec(`UPDATE admin SET password_hash = ?, password_changed_at = ? WHERE id = 1`, h, time.Now().UnixMilli())
	} else {
		_, err = d.Exec(`UPDATE members SET password_hash = ? WHERE id = ?`, h, id)
	}
	if err != nil {
		return err
	}
	if _, err := d.Exec(`DELETE FROM sessions WHERE member_id = ?`, id); err != nil {
		return err
	}
	audit.Record(d, audit.Event{Action: "password.reset", OK: true, IP: cliClient.IP, UserAgent: cliClient.UserAgent, Target: cmpUser(user), Actor: cliActor})
	fmt.Fprintf(os.Stderr, "Password changed for %s; their sessions were signed out.\n", cmpUser(user))
	return nil
}

func cmpUser(u string) string {
	if u == "" {
		return "the owner"
	}
	return u
}

func reset2FA(args []string) error {
	user, err := optionalUser(args, "reset-2fa")
	if err != nil {
		return err
	}
	d, svc, err := openExisting()
	if err != nil {
		return err
	}
	defer d.Close()
	id, owner, err := member(d, user)
	if err != nil {
		return err
	}
	if !owner {
		if err := svc.ResetMember2FA(cliClient, id); err != nil {
			return err
		}
	} else {
		for _, q := range []string{
			`UPDATE admin SET totp_secret_enc = NULL, totp_pending_enc = NULL, totp_last_step = 0 WHERE id = 1`,
			`DELETE FROM recovery_codes WHERE member_id = ''`,
			`DELETE FROM sessions WHERE member_id = ''`,
		} {
			if _, err := d.Exec(q); err != nil {
				return err
			}
		}
		audit.Record(d, audit.Event{Action: "2fa.disable", OK: true, IP: cliClient.IP, UserAgent: cliClient.UserAgent, Target: "owner", Detail: "reset from the console", Actor: cliActor})
	}
	fmt.Fprintf(os.Stderr, "2FA turned off for %s; they were signed out. They can turn it on again under Settings.\n", cmpUser(user))
	return nil
}

func unlockMember(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: ops-server unlock USERNAME")
	}
	d, _, err := openExisting()
	if err != nil {
		return err
	}
	defer d.Close()
	id, owner, err := member(d, args[0])
	if err != nil {
		return err
	}
	if owner {
		return errors.New("the owner cannot be disabled; sign-in lockouts are per address and end after 15 minutes or when the server restarts")
	}
	if _, err := d.Exec(`UPDATE members SET disabled = 0 WHERE id = ?`, id); err != nil {
		return err
	}
	audit.Record(d, audit.Event{Action: "member.update", OK: true, IP: cliClient.IP, UserAgent: cliClient.UserAgent, Target: args[0], Detail: "re-enabled from the console", Actor: cliActor})
	fmt.Fprintf(os.Stderr, "%s can sign in again.\n", args[0])
	return nil
}

func listUsers(args []string) error {
	d, svc, err := openExisting()
	if err != nil {
		return err
	}
	defer d.Close()
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "USERNAME\tROLE\t2FA\tSTATE\tLAST SIGN-IN")
	var name string
	var totp []byte
	if err := d.QueryRow(`SELECT username, totp_secret_enc FROM admin WHERE id = 1`).Scan(&name, &totp); err == nil {
		var last int64
		d.QueryRow(`SELECT COALESCE(MAX(ts), 0) FROM audit_events WHERE action = 'login' AND ok = 1 AND detail NOT LIKE '%team member%'`).Scan(&last)
		fmt.Fprintf(w, "%s\towner\t%s\tactive\t%s\n", name, yesNo(totp != nil), when(last))
	} else {
		fmt.Fprintln(w, "(no owner yet)\t\t\t\t")
	}
	list, err := svc.ListMembers()
	if err != nil {
		return err
	}
	for _, m := range list {
		state := "active"
		if m.Disabled {
			state = "disabled"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\n", m.Username, m.Role, yesNo(m.TwoFA), state, when(m.LastLoginAt))
	}
	return w.Flush()
}

func yesNo(b bool) string {
	if b {
		return "on"
	}
	return "off"
}

func listSessions(args []string) error {
	d, svc, err := openExisting()
	if err != nil {
		return err
	}
	defer d.Close()
	list, err := svc.ListSessions()
	if err != nil {
		return err
	}
	if len(list) == 0 {
		fmt.Println("No one is signed in.")
		return nil
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "ID\tUSER\tIP\tLAST ACTIVE\tSIGNED IN\tBROWSER")
	for _, s := range list {
		user := s.Username
		if s.MemberID == "" {
			user = "owner"
		}
		ua := s.UserAgent
		if len(ua) > 40 {
			ua = ua[:40] + "…"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n", s.ID, user, s.IP, when(s.LastSeenAt), when(s.CreatedAt), ua)
	}
	return w.Flush()
}

func logoutAll(args []string) error {
	d, _, err := openExisting()
	if err != nil {
		return err
	}
	defer d.Close()
	res, err := d.Exec(`DELETE FROM sessions`)
	if err != nil {
		return err
	}
	n, _ := res.RowsAffected()
	audit.Record(d, audit.Event{Action: "session.revoke_others", OK: true, IP: cliClient.IP, UserAgent: cliClient.UserAgent, Detail: fmt.Sprintf("%d sessions, from the console", n), Actor: cliActor})
	fmt.Fprintf(os.Stderr, "Signed out %d session(s).\n", n)
	return nil
}

func listAudit(args []string) error {
	n := 30
	if len(args) == 1 {
		v, err := strconv.Atoi(args[0])
		if err != nil || v < 1 || v > 10000 {
			return errors.New("usage: ops-server audit [N] (1-10000)")
		}
		n = v
	} else if len(args) > 1 {
		return errors.New("usage: ops-server audit [N]")
	}
	d, _, err := openExisting()
	if err != nil {
		return err
	}
	defer d.Close()
	rows, err := audit.List(d, "", n)
	if err != nil {
		return err
	}
	w := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	fmt.Fprintln(w, "TIME\tACTION\tOK\tWHO\tIP\tTARGET\tDETAIL")
	for i := len(rows) - 1; i >= 0; i-- { // oldest first, newest at the bottom
		r := rows[i]
		detail := r.Detail
		if len(detail) > 60 {
			detail = detail[:60] + "…"
		}
		ok := "yes"
		if !r.OK {
			ok = "FAILED"
		}
		fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\t%s\n", time.UnixMilli(r.TS).Format("2006-01-02 15:04:05"), r.Action, ok, r.Actor, r.IP, r.Target, detail)
	}
	return w.Flush()
}

// databases lists the SQLite files in the data directory (ops.db, whatsapp.db, ...).
func databases() ([]string, error) {
	list, err := filepath.Glob(filepath.Join(dataDir(), "*.db"))
	if err == nil && len(list) == 0 {
		err = fmt.Errorf("no databases in %s", dataDir())
	}
	return list, err
}

// rawDB opens path without migrating it (it may be another component's database).
func rawDB(path string) (*sql.DB, error) {
	d, err := sql.Open("sqlite", "file:"+path+"?_pragma=busy_timeout(15000)")
	if err == nil {
		d.SetMaxOpenConns(1)
	}
	return d, err
}

func dbCheck(args []string) error {
	list, err := databases()
	if err != nil {
		return err
	}
	bad := 0
	for _, path := range list {
		d, err := rawDB(path)
		if err != nil {
			return err
		}
		var out []string
		rows, err := d.Query(`PRAGMA integrity_check`)
		if err == nil {
			for rows.Next() {
				var s string
				rows.Scan(&s)
				out = append(out, s)
			}
			err = rows.Err()
			rows.Close()
		}
		d.Close()
		name := filepath.Base(path)
		switch {
		case err != nil:
			bad++
			fmt.Printf("%s: %v\n", name, err)
		case len(out) == 1 && out[0] == "ok":
			fmt.Printf("%s: ok\n", name)
		default:
			bad++
			fmt.Printf("%s: %s\n", name, strings.Join(out, "; "))
		}
	}
	if bad > 0 {
		return fmt.Errorf("%d database(s) failed the check", bad)
	}
	return nil
}

func dbVacuum(args []string) error {
	list, err := databases()
	if err != nil {
		return err
	}
	for _, path := range list {
		before := fileSize(path) + fileSize(path+"-wal")
		d, err := rawDB(path)
		if err != nil {
			return err
		}
		_, err = d.Exec(`VACUUM`)
		if err == nil {
			_, err = d.Exec(`PRAGMA wal_checkpoint(TRUNCATE)`)
		}
		d.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		fmt.Printf("%s: %s -> %s\n", filepath.Base(path), human(before), human(fileSize(path)+fileSize(path+"-wal")))
	}
	return nil
}

// snapshot writes a consistent copy of every database to dir (VACUUM INTO), so a
// backup taken while the server runs never catches a half-written page.
func snapshot(args []string) error {
	if len(args) != 1 {
		return errors.New("usage: ops-server snapshot DIR")
	}
	list, err := databases()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(args[0], 0o700); err != nil {
		return err
	}
	for _, path := range list {
		out := filepath.Join(args[0], filepath.Base(path))
		if _, err := os.Stat(out); err == nil {
			return fmt.Errorf("%s already exists", out)
		}
		d, err := rawDB(path)
		if err != nil {
			return err
		}
		_, err = d.Exec(`VACUUM INTO ?`, out)
		d.Close()
		if err != nil {
			return fmt.Errorf("%s: %w", filepath.Base(path), err)
		}
		if err := os.Chmod(out, 0o600); err != nil {
			return err
		}
		fmt.Println(out)
	}
	return nil
}

func fileSize(path string) int64 {
	if fi, err := os.Stat(path); err == nil {
		return fi.Size()
	}
	return 0
}

func human(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}
