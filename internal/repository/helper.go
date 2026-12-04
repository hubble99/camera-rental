package repository

import (
	"database/sql"
	"fmt"
)

// kode error PostgreSQL untuk pelanggaran UNIQUE (mis. email sudah terdaftar)
const uniqueViolation = "23505"

// kode error PostgreSQL untuk pelanggaran FOREIGN KEY, mis. menghapus user yang
// masih dirujuk bookings.user_id (ON DELETE RESTRICT), atau insert dengan user_id yang tidak ada
const foreignKeyViolation = "23503"

// checkAffected mengembalikan notFoundErr kalau tidak ada baris yang berubah
// setelah UPDATE/DELETE (artinya data dengan id tersebut tidak ada).
func checkAffected(res sql.Result, notFoundErr error) error {
	n, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if n == 0 {
		return notFoundErr
	}
	return nil
}
