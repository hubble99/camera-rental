package domain

// Nilai kolom users.role. Harus sama dengan CHECK (role IN ('user', 'admin')) di ddl.sql.
const (
	RoleUser  = "user"
	RoleAdmin = "admin"
)
