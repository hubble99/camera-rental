package repository

import (
	"fmt"
	"net/smtp"

	"camera-rental/internal/domain"
)

// gmailSender mengirim email lewat SMTP Gmail (pihak ketiga: Google).
type gmailSender struct {
	host     string // smtp.gmail.com
	port     string // 587
	from     string // alamat Gmail pengirim
	password string // App Password Google (bukan password akun)
}

func NewEmailSender(host, port, from, password string) domain.EmailSender {
	return &gmailSender{host: host, port: port, from: from, password: password}
}

// SendRegisterNotification mengirim email pemberitahuan bahwa akun berhasil dibuat.
func (s *gmailSender) SendRegisterNotification(to, fullName string) error {
	subject := "Registrasi Berhasil - Camera Rental"
	body := fmt.Sprintf(
		"Halo %s,\r\n\r\n"+
			"Akun kamu dengan email %s berhasil terdaftar di Camera Rental.\r\n"+
			"Silakan login untuk mulai menyewa kamera.\r\n\r\n"+
			"Salam,\r\nTim Camera Rental\r\n",
		fullName, to,
	)

	// Format email mentah: header, baris kosong, lalu isi.
	msg := "From: Camera Rental <" + s.from + ">\r\n" +
		"To: " + to + "\r\n" +
		"Subject: " + subject + "\r\n" +
		"MIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n" +
		"\r\n" +
		body

	// Login ke server SMTP Gmail memakai email + App Password.
	auth := smtp.PlainAuth("", s.from, s.password, s.host)

	// SendMail otomatis upgrade koneksi ke TLS (STARTTLS) di port 587.
	if err := smtp.SendMail(s.host+":"+s.port, auth, s.from, []string{to}, []byte(msg)); err != nil {
		return fmt.Errorf("send email to %s: %w", to, err)
	}

	return nil
}
