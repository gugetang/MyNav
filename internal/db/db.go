package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	_ "modernc.org/sqlite"
)

// DB wraps the SQLite connection.
type DB struct {
	conn *sql.DB
}

type User struct {
	ID           int64  `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"-"`
	CreatedAt    int64  `json:"created_at"`
}

type Group struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	SortOrder int64  `json:"sort_order"`
	CreatedAt int64  `json:"created_at"`
}

type Site struct {
	ID          int64  `json:"id"`
	GroupID     int64  `json:"group_id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
	SortOrder   int64  `json:"sort_order"`
	CreatedAt   int64  `json:"created_at"`
}

// PublicSite is the shape exposed on the public endpoint.
type PublicSite struct {
	ID          int64  `json:"id"`
	Title       string `json:"title"`
	URL         string `json:"url"`
	Description string `json:"description"`
	Icon        string `json:"icon"`
}

// PublicGroup is the shape exposed on the public endpoint.
type PublicGroup struct {
	ID    int64        `json:"id"`
	Name  string       `json:"name"`
	Sites []PublicSite `json:"sites"`
}

type Settings struct {
	IconStyle string `json:"icon_style"`
	Theme     string `json:"theme"`
}

type Backup struct {
	Version    int               `json:"version"`
	ExportedAt string            `json:"exported_at"`
	Groups     []Group           `json:"groups"`
	Sites      []Site            `json:"sites"`
	Settings   map[string]string `json:"settings"`
}

const (
	DefaultIconStyle = "square"
	DefaultTheme     = "system"
)

var validIconStyles = map[string]bool{"square": true, "rect": true}
var validThemes = map[string]bool{"system": true, "light": true, "dark": true}

func ValidIconStyle(v string) bool { return validIconStyles[v] }
func ValidTheme(v string) bool     { return validThemes[v] }

// Open creates the data directory if needed, opens (or creates) the SQLite
// database and applies the schema plus the first-run seed.
func Open(dataDir string) (*DB, error) {
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		return nil, fmt.Errorf("create data dir: %w", err)
	}
	dbPath := filepath.Join(dataDir, "mynav.db")
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	conn.SetMaxOpenConns(1)
	d := &DB{conn: conn}
	if err := d.migrate(); err != nil {
		conn.Close()
		return nil, err
	}
	if err := d.seed(); err != nil {
		conn.Close()
		return nil, err
	}
	return d, nil
}

func (d *DB) Close() error { return d.conn.Close() }

func (d *DB) migrate() error {
	stmts := []string{
		`CREATE TABLE IF NOT EXISTS users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			username TEXT UNIQUE NOT NULL,
			password_hash TEXT NOT NULL,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS groups (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sites (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			group_id INTEGER NOT NULL,
			title TEXT NOT NULL,
			url TEXT NOT NULL,
			description TEXT NOT NULL DEFAULT '',
			icon TEXT NOT NULL DEFAULT '',
			sort_order INTEGER NOT NULL DEFAULT 0,
			created_at INTEGER NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS settings (
			key TEXT PRIMARY KEY,
			value TEXT NOT NULL
		)`,
		`CREATE TABLE IF NOT EXISTS sessions (
			token TEXT PRIMARY KEY,
			user_id INTEGER NOT NULL,
			expires_at INTEGER NOT NULL
		)`,
	}
	for _, s := range stmts {
		if _, err := d.conn.Exec(s); err != nil {
			return fmt.Errorf("migrate: %w", err)
		}
	}
	return nil
}

// seed inserts one starter group with two example sites when the database
// has no groups yet, so the panel is never empty on first run.
func (d *DB) seed() error {
	var n int
	if err := d.conn.QueryRow(`SELECT COUNT(*) FROM groups`).Scan(&n); err != nil {
		return fmt.Errorf("seed check: %w", err)
	}
	if n > 0 {
		return nil
	}
	now := time.Now().Unix()
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	res, err := tx.Exec(`INSERT INTO groups (name, sort_order, created_at) VALUES (?, ?, ?)`, "常用", 0, now)
	if err != nil {
		return fmt.Errorf("seed group: %w", err)
	}
	gid, err := res.LastInsertId()
	if err != nil {
		return fmt.Errorf("seed group id: %w", err)
	}
	seeds := []struct{ title, url string }{
		{"GitHub", "https://github.com"},
		{"Google", "https://www.google.com"},
	}
	for i, s := range seeds {
		if _, err := tx.Exec(
			`INSERT INTO sites (group_id, title, url, description, icon, sort_order, created_at) VALUES (?, ?, ?, '', '', ?, ?)`,
			gid, s.title, s.url, i, now); err != nil {
			return fmt.Errorf("seed site: %w", err)
		}
	}
	return tx.Commit()
}

// ---- users ----

func (d *DB) UserCount() (int, error) {
	var n int
	err := d.conn.QueryRow(`SELECT COUNT(*) FROM users`).Scan(&n)
	return n, err
}

func (d *DB) CreateUser(username, passwordHash string) (*User, error) {
	now := time.Now().Unix()
	res, err := d.conn.Exec(
		`INSERT INTO users (username, password_hash, created_at) VALUES (?, ?, ?)`,
		username, passwordHash, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &User{ID: id, Username: username, PasswordHash: passwordHash, CreatedAt: now}, nil
}

func (d *DB) GetUserByUsername(username string) (*User, error) {
	u := &User{}
	err := d.conn.QueryRow(
		`SELECT id, username, password_hash, created_at FROM users WHERE username = ?`,
		username).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

func (d *DB) GetUserByID(id int64) (*User, error) {
	u := &User{}
	err := d.conn.QueryRow(
		`SELECT id, username, password_hash, created_at FROM users WHERE id = ?`,
		id).Scan(&u.ID, &u.Username, &u.PasswordHash, &u.CreatedAt)
	if err != nil {
		return nil, err
	}
	return u, nil
}

// ---- sessions ----

func (d *DB) CreateSession(token string, userID int64, expiresAt int64) error {
	_, err := d.conn.Exec(
		`INSERT INTO sessions (token, user_id, expires_at) VALUES (?, ?, ?)`,
		token, userID, expiresAt)
	return err
}

// GetSessionUser returns the user for a valid, unexpired session token.
func (d *DB) GetSessionUser(token string) (*User, error) {
	var userID, expiresAt int64
	err := d.conn.QueryRow(
		`SELECT user_id, expires_at FROM sessions WHERE token = ?`,
		token).Scan(&userID, &expiresAt)
	if err != nil {
		return nil, err
	}
	if expiresAt <= time.Now().Unix() {
		_, _ = d.conn.Exec(`DELETE FROM sessions WHERE token = ?`, token)
		return nil, sql.ErrNoRows
	}
	return d.GetUserByID(userID)
}

func (d *DB) DeleteSession(token string) error {
	_, err := d.conn.Exec(`DELETE FROM sessions WHERE token = ?`, token)
	return err
}

func (d *DB) DeleteExpiredSessions() {
	_, _ = d.conn.Exec(`DELETE FROM sessions WHERE expires_at <= ?`, time.Now().Unix())
}

// ---- groups ----

func (d *DB) ListGroups() ([]Group, error) {
	rows, err := d.conn.Query(
		`SELECT id, name, sort_order, created_at FROM groups ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Group{}
	for rows.Next() {
		var g Group
		if err := rows.Scan(&g.ID, &g.Name, &g.SortOrder, &g.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, g)
	}
	return out, rows.Err()
}

func (d *DB) GetGroup(id int64) (*Group, error) {
	g := &Group{}
	err := d.conn.QueryRow(
		`SELECT id, name, sort_order, created_at FROM groups WHERE id = ?`,
		id).Scan(&g.ID, &g.Name, &g.SortOrder, &g.CreatedAt)
	if err != nil {
		return nil, err
	}
	return g, nil
}

func (d *DB) CreateGroup(name string) (*Group, error) {
	var maxOrder sql.NullInt64
	err := d.conn.QueryRow(`SELECT MAX(sort_order) FROM groups`).Scan(&maxOrder)
	if err != nil {
		return nil, err
	}
	sortOrder := int64(0)
	if maxOrder.Valid {
		sortOrder = maxOrder.Int64 + 1
	}
	now := time.Now().Unix()
	res, err := d.conn.Exec(
		`INSERT INTO groups (name, sort_order, created_at) VALUES (?, ?, ?)`,
		name, sortOrder, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Group{ID: id, Name: name, SortOrder: sortOrder, CreatedAt: now}, nil
}

func (d *DB) UpdateGroup(id int64, name string) (*Group, error) {
	if _, err := d.conn.Exec(`UPDATE groups SET name = ? WHERE id = ?`, name, id); err != nil {
		return nil, err
	}
	return d.GetGroup(id)
}

// DeleteGroup removes a group and all of its sites.
func (d *DB) DeleteGroup(id int64) error {
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM sites WHERE group_id = ?`, id); err != nil {
		return err
	}
	res, err := tx.Exec(`DELETE FROM groups WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return tx.Commit()
}

// ReorderGroups renumbers sort_order 0..N in the given order. ids must cover
// exactly the set of existing groups.
func (d *DB) ReorderGroups(ids []int64) error {
	existing, err := d.ListGroups()
	if err != nil {
		return err
	}
	if len(ids) != len(existing) {
		return fmt.Errorf("ids must cover all %d groups", len(existing))
	}
	seen := make(map[int64]bool, len(existing))
	for _, g := range existing {
		seen[g.ID] = true
	}
	for _, id := range ids {
		if !seen[id] {
			return fmt.Errorf("group %d does not exist", id)
		}
	}
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec(`UPDATE groups SET sort_order = ? WHERE id = ?`, i, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- sites ----

func (d *DB) ListSites() ([]Site, error) {
	rows, err := d.conn.Query(
		`SELECT id, group_id, title, url, description, icon, sort_order, created_at FROM sites ORDER BY sort_order ASC, id ASC`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Site{}
	for rows.Next() {
		var s Site
		if err := rows.Scan(&s.ID, &s.GroupID, &s.Title, &s.URL, &s.Description, &s.Icon, &s.SortOrder, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (d *DB) ListSitesByGroup(groupID int64) ([]Site, error) {
	rows, err := d.conn.Query(
		`SELECT id, group_id, title, url, description, icon, sort_order, created_at FROM sites WHERE group_id = ? ORDER BY sort_order ASC, id ASC`,
		groupID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []Site{}
	for rows.Next() {
		var s Site
		if err := rows.Scan(&s.ID, &s.GroupID, &s.Title, &s.URL, &s.Description, &s.Icon, &s.SortOrder, &s.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, s)
	}
	return out, rows.Err()
}

func (d *DB) GetSite(id int64) (*Site, error) {
	s := &Site{}
	err := d.conn.QueryRow(
		`SELECT id, group_id, title, url, description, icon, sort_order, created_at FROM sites WHERE id = ?`,
		id).Scan(&s.ID, &s.GroupID, &s.Title, &s.URL, &s.Description, &s.Icon, &s.SortOrder, &s.CreatedAt)
	if err != nil {
		return nil, err
	}
	return s, nil
}

func (d *DB) CreateSite(groupID int64, title, url, description, icon string) (*Site, error) {
	var maxOrder sql.NullInt64
	err := d.conn.QueryRow(`SELECT MAX(sort_order) FROM sites WHERE group_id = ?`, groupID).Scan(&maxOrder)
	if err != nil {
		return nil, err
	}
	sortOrder := int64(0)
	if maxOrder.Valid {
		sortOrder = maxOrder.Int64 + 1
	}
	now := time.Now().Unix()
	res, err := d.conn.Exec(
		`INSERT INTO sites (group_id, title, url, description, icon, sort_order, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		groupID, title, url, description, icon, sortOrder, now)
	if err != nil {
		return nil, err
	}
	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}
	return &Site{ID: id, GroupID: groupID, Title: title, URL: url, Description: description, Icon: icon, SortOrder: sortOrder, CreatedAt: now}, nil
}

// UpdateSite updates all fields of a site; moving it to another group puts
// it at the end of that group's order.
func (d *DB) UpdateSite(id, groupID int64, title, url, description, icon string) (*Site, error) {
	cur, err := d.GetSite(id)
	if err != nil {
		return nil, err
	}
	sortOrder := cur.SortOrder
	if groupID != cur.GroupID {
		var maxOrder sql.NullInt64
		if err := d.conn.QueryRow(`SELECT MAX(sort_order) FROM sites WHERE group_id = ?`, groupID).Scan(&maxOrder); err != nil {
			return nil, err
		}
		sortOrder = 0
		if maxOrder.Valid {
			sortOrder = maxOrder.Int64 + 1
		}
	}
	_, err = d.conn.Exec(
		`UPDATE sites SET group_id = ?, title = ?, url = ?, description = ?, icon = ?, sort_order = ? WHERE id = ?`,
		groupID, title, url, description, icon, sortOrder, id)
	if err != nil {
		return nil, err
	}
	return d.GetSite(id)
}

func (d *DB) DeleteSite(id int64) error {
	res, err := d.conn.Exec(`DELETE FROM sites WHERE id = ?`, id)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return sql.ErrNoRows
	}
	return nil
}

// ReorderSites renumbers sort_order 0..N within one group. ids must cover
// exactly the sites of that group.
func (d *DB) ReorderSites(groupID int64, ids []int64) error {
	existing, err := d.ListSitesByGroup(groupID)
	if err != nil {
		return err
	}
	if len(ids) != len(existing) {
		return fmt.Errorf("ids must cover all %d sites of the group", len(existing))
	}
	seen := make(map[int64]bool, len(existing))
	for _, s := range existing {
		seen[s.ID] = true
	}
	for _, id := range ids {
		if !seen[id] {
			return fmt.Errorf("site %d does not exist in this group", id)
		}
	}
	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	for i, id := range ids {
		if _, err := tx.Exec(`UPDATE sites SET sort_order = ? WHERE id = ?`, i, id); err != nil {
			return err
		}
	}
	return tx.Commit()
}

// ---- settings ----

func (d *DB) GetSettings() (Settings, error) {
	s := Settings{IconStyle: DefaultIconStyle, Theme: DefaultTheme}
	rows, err := d.conn.Query(`SELECT key, value FROM settings`)
	if err != nil {
		return s, err
	}
	defer rows.Close()
	for rows.Next() {
		var k, v string
		if err := rows.Scan(&k, &v); err != nil {
			return s, err
		}
		switch k {
		case "icon_style":
			if ValidIconStyle(v) {
				s.IconStyle = v
			}
		case "theme":
			if ValidTheme(v) {
				s.Theme = v
			}
		}
	}
	return s, rows.Err()
}

func (d *DB) SetSettings(iconStyle, theme *string) (Settings, error) {
	tx, err := d.conn.Begin()
	if err != nil {
		return Settings{}, err
	}
	defer tx.Rollback()
	if iconStyle != nil {
		if _, err := tx.Exec(
			`INSERT INTO settings (key, value) VALUES ('icon_style', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
			*iconStyle); err != nil {
			return Settings{}, err
		}
	}
	if theme != nil {
		if _, err := tx.Exec(
			`INSERT INTO settings (key, value) VALUES ('theme', ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`,
			*theme); err != nil {
			return Settings{}, err
		}
	}
	if err := tx.Commit(); err != nil {
		return Settings{}, err
	}
	return d.GetSettings()
}

// ---- public data ----

// ListPublicGroups returns groups with their nested sites, ordered for display.
func (d *DB) ListPublicGroups() ([]PublicGroup, error) {
	groups, err := d.ListGroups()
	if err != nil {
		return nil, err
	}
	out := make([]PublicGroup, 0, len(groups))
	for _, g := range groups {
		sites, err := d.ListSitesByGroup(g.ID)
		if err != nil {
			return nil, err
		}
		ps := make([]PublicSite, 0, len(sites))
		for _, s := range sites {
			ps = append(ps, PublicSite{ID: s.ID, Title: s.Title, URL: s.URL, Description: s.Description, Icon: s.Icon})
		}
		out = append(out, PublicGroup{ID: g.ID, Name: g.Name, Sites: ps})
	}
	return out, nil
}

// ---- backup ----

func (d *DB) Export() (*Backup, error) {
	groups, err := d.ListGroups()
	if err != nil {
		return nil, err
	}
	sites, err := d.ListSites()
	if err != nil {
		return nil, err
	}
	settings, err := d.GetSettings()
	if err != nil {
		return nil, err
	}
	return &Backup{
		Version:    1,
		ExportedAt: time.Now().UTC().Format(time.RFC3339),
		Groups:     groups,
		Sites:      sites,
		Settings: map[string]string{
			"icon_style": settings.IconStyle,
			"theme":      settings.Theme,
		},
	}, nil
}

// Import validates the backup first, then replaces all groups, sites and
// settings inside a single transaction.
func (d *DB) Import(b *Backup) error {
	if b.Version != 1 {
		return fmt.Errorf("unsupported backup version: %d", b.Version)
	}
	if b.Groups == nil {
		b.Groups = []Group{}
	}
	if b.Sites == nil {
		b.Sites = []Site{}
	}
	groupIDs := make(map[int64]bool, len(b.Groups))
	for _, g := range b.Groups {
		if g.Name == "" {
			return fmt.Errorf("group name must not be empty")
		}
		if g.ID != 0 {
			if groupIDs[g.ID] {
				return fmt.Errorf("duplicate group id %d", g.ID)
			}
			groupIDs[g.ID] = true
		}
	}
	for _, s := range b.Sites {
		if s.Title == "" || s.URL == "" {
			return fmt.Errorf("site title and url must not be empty")
		}
		if s.GroupID == 0 || !groupIDs[s.GroupID] {
			return fmt.Errorf("site %q references unknown group %d", s.Title, s.GroupID)
		}
	}
	if v, ok := b.Settings["icon_style"]; ok && !ValidIconStyle(v) {
		return fmt.Errorf("invalid icon_style: %q", v)
	}
	if v, ok := b.Settings["theme"]; ok && !ValidTheme(v) {
		return fmt.Errorf("invalid theme: %q", v)
	}

	tx, err := d.conn.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err := tx.Exec(`DELETE FROM sites`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM groups`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM settings`); err != nil {
		return err
	}
	if _, err := tx.Exec(`DELETE FROM sqlite_sequence WHERE name IN ('groups', 'sites')`); err != nil {
		return err
	}
	now := time.Now().Unix()
	for _, g := range b.Groups {
		createdAt := g.CreatedAt
		if createdAt == 0 {
			createdAt = now
		}
		if g.ID != 0 {
			_, err = tx.Exec(`INSERT INTO groups (id, name, sort_order, created_at) VALUES (?, ?, ?, ?)`,
				g.ID, g.Name, g.SortOrder, createdAt)
		} else {
			_, err = tx.Exec(`INSERT INTO groups (name, sort_order, created_at) VALUES (?, ?, ?)`,
				g.Name, g.SortOrder, createdAt)
		}
		if err != nil {
			return fmt.Errorf("import group: %w", err)
		}
	}
	for _, s := range b.Sites {
		createdAt := s.CreatedAt
		if createdAt == 0 {
			createdAt = now
		}
		if s.ID != 0 {
			_, err = tx.Exec(`INSERT INTO sites (id, group_id, title, url, description, icon, sort_order, created_at) VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
				s.ID, s.GroupID, s.Title, s.URL, s.Description, s.Icon, s.SortOrder, createdAt)
		} else {
			_, err = tx.Exec(`INSERT INTO sites (group_id, title, url, description, icon, sort_order, created_at) VALUES (?, ?, ?, ?, ?, ?, ?)`,
				s.GroupID, s.Title, s.URL, s.Description, s.Icon, s.SortOrder, createdAt)
		}
		if err != nil {
			return fmt.Errorf("import site: %w", err)
		}
	}
	for k, v := range b.Settings {
		if _, err := tx.Exec(`INSERT INTO settings (key, value) VALUES (?, ?)`, k, v); err != nil {
			return fmt.Errorf("import setting: %w", err)
		}
	}
	return tx.Commit()
}
