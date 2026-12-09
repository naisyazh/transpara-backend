package email

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/smtp"

	"github.com/transpara/backend/config"
)

// EmailService menangani pengiriman email melalui Gmail SMTP.
type EmailService struct {
	cfg *config.Config
}

// NewEmailService membuat instance EmailService baru.
func NewEmailService(cfg *config.Config) *EmailService {
	return &EmailService{cfg: cfg}
}

// SendOTP mengirim email berisi kode OTP ke alamat tujuan.
// Email dikirim menggunakan STARTTLS pada port 587.
//
// Parameter:
//   - toEmail : alamat email penerima (email yang dimasukkan user saat register)
//   - toName  : nama penerima untuk sapaan di body email
//   - otpCode : kode OTP 6 digit yang sudah di-generate
func (s *EmailService) SendOTP(toEmail, toName, otpCode string) error {
	// ── 0. Pastikan kredensial SMTP sudah diisi di .env ───────────
	// Tanpa ini, error yang muncul hanya "gagal mengirim email" tanpa petunjuk.
	if s.cfg.SMTPUsername == "" || s.cfg.SMTPPassword == "" {
		log.Printf("[SMTP] SMTP_USERNAME atau SMTP_PASSWORD kosong, cek file .env lalu restart server")
		return errors.New("konfigurasi SMTP belum lengkap")
	}

	// ── 1. Susun konten email (HTML) ─────────────────────────────
	body, err := buildOTPEmailBody(toName, otpCode, s.cfg.AppName)
	if err != nil {
		return fmt.Errorf("gagal membuat template email: %w", err)
	}

	// ── 2. Susun header email ─────────────────────────────────────
	from := fmt.Sprintf("%s <%s>", s.cfg.SMTPSenderName, s.cfg.SMTPUsername)
	subject := fmt.Sprintf("Kode Verifikasi OTP - %s", s.cfg.AppName)

	// Format pesan email lengkap dengan header MIME
	message := buildEmailMessage(from, toEmail, subject, body)

	// ── 3. Autentikasi ke Gmail SMTP ──────────────────────────────
	// Gmail menggunakan PlainAuth dengan App Password
	auth := smtp.PlainAuth(
		"",
		s.cfg.SMTPUsername,
		s.cfg.SMTPPassword,
		s.cfg.SMTPHost,
	)

	// ── 4. Kirim email via STARTTLS (port 587) ────────────────────
	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)
	err = smtp.SendMail(
		addr,
		auth,
		s.cfg.SMTPUsername,
		[]string{toEmail},
		[]byte(message),
	)
	if err != nil {
		// Detail error hanya masuk log server, tidak dikirim ke client.
		// Pesan password tidak ikut tercetak, hanya alasan penolakan dari server SMTP.
		log.Printf("[SMTP] gagal mengirim OTP ke %s lewat %s: %v", toEmail, addr, err)
		return fmt.Errorf("gagal mengirim email: %w", err)
	}

	return nil
}

// buildOTPEmailBody membuat body email HTML menggunakan template.
func buildOTPEmailBody(name, otpCode, appName string) (string, error) {
	const tmpl = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; margin: 0; padding: 20px; }
    .container { max-width: 480px; margin: 0 auto; background: #ffffff; border-radius: 8px; padding: 32px; }
    .header { text-align: center; margin-bottom: 24px; }
    .header h2 { color: #2563eb; margin: 0; }
    .otp-box { background: #eff6ff; border: 2px dashed #2563eb; border-radius: 8px;
                text-align: center; padding: 20px; margin: 24px 0; }
    .otp-code { font-size: 36px; font-weight: bold; letter-spacing: 8px; color: #1d4ed8; }
    .info { color: #6b7280; font-size: 14px; line-height: 1.6; }
    .warning { color: #dc2626; font-size: 13px; margin-top: 16px; }
    .footer { text-align: center; color: #9ca3af; font-size: 12px; margin-top: 24px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h2>{{ .AppName }}</h2>
      <p style="color:#6b7280; margin:4px 0 0;">Verifikasi Akun Anda</p>
    </div>

    <p class="info">Halo <strong>{{ .Name }}</strong>,</p>
    <p class="info">Gunakan kode OTP berikut untuk memverifikasi akun Anda:</p>

    <div class="otp-box">
      <div class="otp-code">{{ .OTPCode }}</div>
    </div>

    <p class="info">Kode ini berlaku selama <strong>5 menit</strong> dan hanya bisa digunakan satu kali.</p>
    <p class="warning">⚠️ Jangan bagikan kode ini kepada siapapun, termasuk tim {{ .AppName }}.</p>

    <div class="footer">
      <p>Email ini dikirim otomatis oleh sistem {{ .AppName }}.<br>Abaikan jika Anda tidak merasa mendaftar.</p>
    </div>
  </div>
</body>
</html>`

	t, err := template.New("otp").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = t.Execute(&buf, map[string]string{
		"Name":    name,
		"OTPCode": otpCode,
		"AppName": appName,
	})
	if err != nil {
		return "", err
	}

	return buf.String(), nil
}

// buildEmailMessage menyusun pesan email lengkap dengan header MIME.
func buildEmailMessage(from, to, subject, htmlBody string) string {
	return fmt.Sprintf(
		"From: %s\r\nTo: %s\r\nSubject: %s\r\n"+
			"MIME-Version: 1.0\r\n"+
			"Content-Type: text/html; charset=\"UTF-8\"\r\n\r\n%s",
		from, to, subject, htmlBody,
	)
}

// SendWelcome mengirim email selamat datang setelah akun berhasil diverifikasi.
func (s *EmailService) SendWelcome(toEmail, toName string) error {
	if s.cfg.SMTPUsername == "" || s.cfg.SMTPPassword == "" {
		return errors.New("konfigurasi SMTP belum lengkap")
	}

	body, err := buildWelcomeEmailBody(toName, s.cfg.AppName)
	if err != nil {
		return fmt.Errorf("gagal membuat template email: %w", err)
	}

	from := fmt.Sprintf("%s <%s>", s.cfg.SMTPSenderName, s.cfg.SMTPUsername)
	subject := fmt.Sprintf("Selamat Datang di %s! 🎉", s.cfg.AppName)
	message := buildEmailMessage(from, toEmail, subject, body)

	auth := smtp.PlainAuth("", s.cfg.SMTPUsername, s.cfg.SMTPPassword, s.cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)

	if err := smtp.SendMail(addr, auth, s.cfg.SMTPUsername, []string{toEmail}, []byte(message)); err != nil {
		log.Printf("[SMTP] gagal mengirim welcome email ke %s: %v", toEmail, err)
		return fmt.Errorf("gagal mengirim email: %w", err)
	}

	return nil
}

// buildWelcomeEmailBody membuat body email HTML untuk sambutan user baru.
func buildWelcomeEmailBody(name, appName string) (string, error) {
	const tmpl = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; margin: 0; padding: 20px; }
    .container { max-width: 480px; margin: 0 auto; background: #ffffff; border-radius: 8px; padding: 32px; }
    .header { text-align: center; margin-bottom: 24px; }
    .header h2 { color: #2563eb; margin: 0; }
    .welcome-box { background: #f0fdf4; border: 2px solid #22c55e; border-radius: 8px;
                   text-align: center; padding: 20px; margin: 24px 0; }
    .welcome-icon { font-size: 48px; }
    .info { color: #374151; font-size: 15px; line-height: 1.8; }
    .footer { text-align: center; color: #9ca3af; font-size: 12px; margin-top: 24px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h2>{{ .AppName }}</h2>
    </div>
    <div class="welcome-box">
      <div class="welcome-icon">🎉</div>
      <h3 style="color:#16a34a; margin:8px 0;">Akun Anda Aktif!</h3>
    </div>
    <p class="info">Halo <strong>{{ .Name }}</strong>,</p>
    <p class="info">Selamat! Akun Anda di <strong>{{ .AppName }}</strong> telah berhasil diverifikasi dan siap digunakan.</p>
    <p class="info">Dengan {{ .AppName }}, Anda dapat:</p>
    <ul class="info">
      <li>Memantau keuangan kelompok secara transparan</li>
      <li>Mengajukan dan menyetujui pengeluaran bersama</li>
      <li>Melihat riwayat transaksi kapan saja</li>
    </ul>
    <div class="footer">
      <p>Email ini dikirim otomatis oleh sistem {{ .AppName }}.</p>
    </div>
  </div>
</body>
</html>`

	t, err := template.New("welcome").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = t.Execute(&buf, map[string]string{
		"Name":    name,
		"AppName": appName,
	})
	return buf.String(), err
}

// SendLoginNotification mengirim notifikasi email saat user berhasil login.
func (s *EmailService) SendLoginNotification(toEmail, toName, loginTime string) error {
	if s.cfg.SMTPUsername == "" || s.cfg.SMTPPassword == "" {
		return errors.New("konfigurasi SMTP belum lengkap")
	}

	body, err := buildLoginNotificationBody(toName, loginTime, s.cfg.AppName)
	if err != nil {
		return fmt.Errorf("gagal membuat template email: %w", err)
	}

	from := fmt.Sprintf("%s <%s>", s.cfg.SMTPSenderName, s.cfg.SMTPUsername)
	subject := fmt.Sprintf("Notifikasi Login - %s", s.cfg.AppName)
	message := buildEmailMessage(from, toEmail, subject, body)

	auth := smtp.PlainAuth("", s.cfg.SMTPUsername, s.cfg.SMTPPassword, s.cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)

	if err := smtp.SendMail(addr, auth, s.cfg.SMTPUsername, []string{toEmail}, []byte(message)); err != nil {
		log.Printf("[SMTP] gagal mengirim notifikasi login ke %s: %v", toEmail, err)
		return fmt.Errorf("gagal mengirim email: %w", err)
	}

	return nil
}

// buildLoginNotificationBody membuat body email HTML untuk notifikasi login.
func buildLoginNotificationBody(name, loginTime, appName string) (string, error) {
	const tmpl = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; margin: 0; padding: 20px; }
    .container { max-width: 480px; margin: 0 auto; background: #ffffff; border-radius: 8px; padding: 32px; }
    .header { text-align: center; margin-bottom: 24px; }
    .header h2 { color: #2563eb; margin: 0; }
    .info-box { background: #eff6ff; border-left: 4px solid #2563eb; padding: 16px; margin: 20px 0; border-radius: 4px; }
    .info { color: #374151; font-size: 15px; line-height: 1.8; }
    .warning { color: #dc2626; font-size: 13px; margin-top: 16px; }
    .footer { text-align: center; color: #9ca3af; font-size: 12px; margin-top: 24px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h2>{{ .AppName }}</h2>
      <p style="color:#6b7280; margin:4px 0 0;">Notifikasi Keamanan Akun</p>
    </div>
    <p class="info">Halo <strong>{{ .Name }}</strong>,</p>
    <p class="info">Kami mendeteksi login baru ke akun Anda:</p>
    <div class="info-box">
      <p style="margin:0; color:#1e40af;"><strong>🕐 Waktu:</strong> {{ .LoginTime }}</p>
    </div>
    <p class="warning">⚠️ Jika Anda tidak melakukan login ini, segera ganti password Anda melalui menu <em>Ganti Password</em>.</p>
    <div class="footer">
      <p>Email ini dikirim otomatis oleh sistem {{ .AppName }}.</p>
    </div>
  </div>
</body>
</html>`

	t, err := template.New("loginNotif").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = t.Execute(&buf, map[string]string{
		"Name":      name,
		"LoginTime": loginTime,
		"AppName":   appName,
	})
	return buf.String(), err
}

// SendPasswordReset mengirim email berisi OTP untuk reset password.
func (s *EmailService) SendPasswordReset(toEmail, toName, otpCode string) error {
	if s.cfg.SMTPUsername == "" || s.cfg.SMTPPassword == "" {
		return errors.New("konfigurasi SMTP belum lengkap")
	}

	body, err := buildPasswordResetEmailBody(toName, otpCode, s.cfg.AppName)
	if err != nil {
		return fmt.Errorf("gagal membuat template email: %w", err)
	}

	from := fmt.Sprintf("%s <%s>", s.cfg.SMTPSenderName, s.cfg.SMTPUsername)
	subject := fmt.Sprintf("Reset Password - %s", s.cfg.AppName)
	message := buildEmailMessage(from, toEmail, subject, body)

	auth := smtp.PlainAuth("", s.cfg.SMTPUsername, s.cfg.SMTPPassword, s.cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)

	if err := smtp.SendMail(addr, auth, s.cfg.SMTPUsername, []string{toEmail}, []byte(message)); err != nil {
		log.Printf("[SMTP] gagal mengirim email reset password ke %s: %v", toEmail, err)
		return fmt.Errorf("gagal mengirim email: %w", err)
	}

	return nil
}

// buildPasswordResetEmailBody membuat body email HTML untuk reset password.
func buildPasswordResetEmailBody(name, otpCode, appName string) (string, error) {
	const tmpl = `<!DOCTYPE html>
<html>
<head>
  <meta charset="UTF-8">
  <style>
    body { font-family: Arial, sans-serif; background: #f4f4f4; margin: 0; padding: 20px; }
    .container { max-width: 480px; margin: 0 auto; background: #ffffff; border-radius: 8px; padding: 32px; }
    .header { text-align: center; margin-bottom: 24px; }
    .header h2 { color: #dc2626; margin: 0; }
    .otp-box { background: #fef2f2; border: 2px dashed #dc2626; border-radius: 8px;
                text-align: center; padding: 20px; margin: 24px 0; }
    .otp-code { font-size: 36px; font-weight: bold; letter-spacing: 8px; color: #dc2626; }
    .info { color: #374151; font-size: 15px; line-height: 1.8; }
    .warning { color: #dc2626; font-size: 13px; margin-top: 16px; }
    .footer { text-align: center; color: #9ca3af; font-size: 12px; margin-top: 24px; }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <h2>🔐 Reset Password</h2>
      <p style="color:#6b7280; margin:4px 0 0;">{{ .AppName }}</p>
    </div>
    <p class="info">Halo <strong>{{ .Name }}</strong>,</p>
    <p class="info">Kami menerima permintaan reset password untuk akun Anda. Gunakan kode OTP berikut:</p>
    <div class="otp-box">
      <div class="otp-code">{{ .OTPCode }}</div>
    </div>
    <p class="info">Kode ini berlaku selama <strong>10 menit</strong> dan hanya bisa digunakan satu kali.</p>
    <p class="warning">⚠️ Jika Anda tidak meminta reset password, abaikan email ini. Password Anda tidak akan berubah.</p>
    <div class="footer">
      <p>Email ini dikirim otomatis oleh sistem {{ .AppName }}.</p>
    </div>
  </div>
</body>
</html>`

	t, err := template.New("passwordReset").Parse(tmpl)
	if err != nil {
		return "", err
	}

	var buf bytes.Buffer
	err = t.Execute(&buf, map[string]string{
		"Name":    name,
		"OTPCode": otpCode,
		"AppName": appName,
	})
	return buf.String(), err
}

// SendNotification mengirim email dengan subject dan body HTML custom.
// Digunakan oleh notification worker untuk mengirim berbagai jenis notifikasi.
func (s *EmailService) SendNotification(toEmail, subject, htmlBody string) error {
	if s.cfg.SMTPUsername == "" || s.cfg.SMTPPassword == "" {
		return errors.New("konfigurasi SMTP belum lengkap")
	}

	from := fmt.Sprintf("%s <%s>", s.cfg.SMTPSenderName, s.cfg.SMTPUsername)
	message := buildEmailMessage(from, toEmail, subject, htmlBody)

	auth := smtp.PlainAuth("", s.cfg.SMTPUsername, s.cfg.SMTPPassword, s.cfg.SMTPHost)
	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)

	if err := smtp.SendMail(addr, auth, s.cfg.SMTPUsername, []string{toEmail}, []byte(message)); err != nil {
		log.Printf("[SMTP] gagal mengirim notifikasi ke %s: %v", toEmail, err)
		return fmt.Errorf("gagal mengirim email: %w", err)
	}

	return nil
}

func (s *EmailService) SendPasswordResetOTP(toEmail, toName, otpCode string) error {
	if s.cfg.SMTPUsername == "" || s.cfg.SMTPPassword == "" {
		return errors.New("konfigurasi SMTP belum lengkap")
	}

	body := fmt.Sprintf(`
		<html>
		<body style="font-family:Arial,sans-serif">
			<h2>%s</h2>
			<p>Halo <b>%s</b>,</p>
			<p>Kami menerima permintaan untuk mengatur ulang password akun Anda.</p>
			<h1 style="letter-spacing:8px">%s</h1>
			<p>Kode OTP berlaku selama 5 menit dan hanya dapat digunakan satu kali.</p>
			<p>Jika Anda tidak meminta reset password, abaikan email ini.</p>
			<p>Jangan bagikan kode OTP kepada siapa pun.</p>
		</body>
		</html>
	`, template.HTMLEscapeString(s.cfg.AppName),
		template.HTMLEscapeString(toName),
		template.HTMLEscapeString(otpCode))

	from := fmt.Sprintf("%s <%s>", s.cfg.SMTPSenderName, s.cfg.SMTPUsername)
	subject := fmt.Sprintf("Reset Password - %s", s.cfg.AppName)
	message := buildEmailMessage(from, toEmail, subject, body)

	auth := smtp.PlainAuth(
		"",
		s.cfg.SMTPUsername,
		s.cfg.SMTPPassword,
		s.cfg.SMTPHost,
	)

	addr := fmt.Sprintf("%s:%d", s.cfg.SMTPHost, s.cfg.SMTPPort)

	if err := smtp.SendMail(
		addr,
		auth,
		s.cfg.SMTPUsername,
		[]string{toEmail},
		[]byte(message),
	); err != nil {
		log.Printf("[SMTP] gagal mengirim OTP reset password ke %s: %v", toEmail, err)
		return fmt.Errorf("gagal mengirim email reset password: %w", err)
	}

	return nil
}