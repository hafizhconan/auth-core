package mail

import (
	"fmt"
	"strings"
)

// ResetPasswordBody generates the HTML body for a password reset email.
func ResetPasswordBody(appName, lang, resetLink string) string {
	lang = strings.ToLower(lang)

	title := "Reset Password Akun"
	desc1 := "Kami menerima permintaan untuk mereset kata sandi akun Anda. Silakan gunakan link berikut untuk melanjutkan proses reset password:"
	btnLabel := "Reset Password"
	desc2 := "Link ini hanya berlaku selama 1 jam. Demi keamanan informasi Anda, mohon jangan membagikan link ini kepada siapa pun."
	desc3 := "Apabila Anda tidak merasa melakukan permintaan ini, silakan abaikan email ini."
	regards := "Hormat Kami,"

	if lang == "en" {
		title = "Reset Your Password"
		desc1 = "We received a request to reset your account password. Please use the following link to proceed with the password reset:"
		btnLabel = "Reset Password"
		desc2 = "This link is only valid for 1 hour. For your security, please do not share this link with anyone."
		desc3 = "If you did not request a password reset, please ignore this email."
		regards = "Best Regards,"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>%s</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			margin: 0;
			padding: 0;
			background-color: #f7f7f7;
			color: #333;
			text-align: center;
		}
		.container {
			width: 100%%;
			max-width: 600px;
			margin: 0 auto;
			background-color: #fff;
			padding: 20px;
			border-radius: 8px;
			box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
		}
		h1 { color: #18181B; }
		.reset-button {
			display: inline-block;
			background-color: #18181B;
			color: white;
			padding: 12px 20px;
			text-decoration: none;
			border-radius: 5px;
			font-weight: bold;
			margin-top: 10px;
		}
		.footer {
			margin-top: 20px;
			font-size: 12px;
			color: #888;
		}
		p { font-size: 14px; }
	</style>
</head>
<body>
	<div class="container">
		<h1>%s</h1>
		<p>%s</p>
		<a href="%s" style="color:white!important" class="reset-button">%s</a>
		<p>%s</p>
		<p>%s</p>
		<div class="footer">
			<p><strong>%s</strong></p>
			<p><strong>%s</strong></p>
		</div>
	</div>
</body>
</html>`, title, title, desc1, resetLink, btnLabel, desc2, desc3, regards, appName)
}

// NotificationBody generates a generic notification email body.
func NotificationBody(appName, lang, name, title, message string) string {
	lang = strings.ToLower(lang)

	toLabel := "Kepada Yth:"
	atPlaceLabel := "Di Tempat"
	regards := "Hormat Kami,"

	if lang == "en" {
		toLabel = "Dear,"
		atPlaceLabel = ""
		regards = "Best Regards,"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head>
	<meta charset="UTF-8">
	<meta name="viewport" content="width=device-width, initial-scale=1.0">
	<title>%s - %s</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			line-height: 1.6;
			margin: 0;
			padding: 20px;
			background-color: #ffffff;
			color: #333;
		}
		.email-content {
			max-width: 600px;
			margin: 0 auto;
		}
		h1 {
			color: #8e44ad;
			font-size: 24px;
			margin-bottom: 20px;
		}
		p {
			margin-bottom: 15px;
			font-size: 14px;
		}
		.greeting { font-weight: bold; margin-bottom: 20px; }
		.signature { margin-top: 30px; }
	</style>
</head>
<body>
	<div class="email-content">
		<h1>%s</h1>
		<div class="greeting">
			%s<br>
			%s<br>
			%s
		</div>
		<p>%s</p>
		<div class="signature">
			<p><strong>%s</strong></p>
			<p><strong>%s</strong></p>
		</div>
	</div>
</body>
</html>`, lang, title, appName, title, toLabel, name, atPlaceLabel, message, regards, appName)
}

// OTPEmailBody generates the HTML body for an OTP verification email.
func OTPEmailBody(appName, lang, name, otpCode string) string {
	lang = strings.ToLower(lang)

	title := "Kode Verifikasi OTP"
	greeting := fmt.Sprintf("Halo %s,", name)
	desc1 := "Gunakan kode berikut untuk menyelesaikan proses login Anda:"
	desc2 := "Kode ini berlaku selama 5 menit. Jangan bagikan kode ini kepada siapa pun."
	desc3 := "Jika Anda tidak mencoba masuk, abaikan email ini dan segera ubah kata sandi Anda."
	regards := "Hormat Kami,"

	if lang == "en" {
		title = "OTP Verification Code"
		greeting = fmt.Sprintf("Hello %s,", name)
		desc1 = "Use the following code to complete your login:"
		desc2 = "This code is valid for 5 minutes. Do not share this code with anyone."
		desc3 = "If you did not attempt to log in, please ignore this email and change your password immediately."
		regards = "Best Regards,"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>%s</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			margin: 0;
			padding: 0;
			background-color: #f7f7f7;
			color: #333;
			text-align: center;
		}
		.container {
			width: 100%%;
			max-width: 600px;
			margin: 0 auto;
			background-color: #fff;
			padding: 20px;
			border-radius: 8px;
			box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
		}
		h1 { color: #18181B; }
		.otp-code {
			font-size: 32px;
			font-weight: bold;
			letter-spacing: 8px;
			color: #18181B;
			background-color: #f0f0f0;
			display: inline-block;
			padding: 12px 24px;
			border-radius: 8px;
			margin: 16px 0;
		}
		.footer {
			margin-top: 20px;
			font-size: 12px;
			color: #888;
		}
		p { font-size: 14px; }
	</style>
</head>
<body>
	<div class="container">
		<h1>%s</h1>
		<p>%s</p>
		<p>%s</p>
		<div class="otp-code">%s</div>
		<p>%s</p>
		<p>%s</p>
		<div class="footer">
			<p><strong>%s</strong></p>
			<p><strong>%s</strong></p>
		</div>
	</div>
</body>
</html>`, title, title, greeting, desc1, otpCode, desc2, desc3, regards, appName)
}

// VerifyEmailBody generates the HTML body for an email verification email.
func VerifyEmailBody(appName, lang, name, verifyLink string) string {
	lang = strings.ToLower(lang)

	title := "Verifikasi Email"
	greeting := fmt.Sprintf("Halo %s,", name)
	desc1 := fmt.Sprintf("Terima kasih telah mendaftar di %s. Silakan klik tombol di bawah ini untuk memverifikasi alamat email Anda:", appName)
	btnLabel := "Verifikasi Email"
	desc2 := "Link ini berlaku selama 24 jam."
	desc3 := "Jika Anda tidak membuat akun ini, Anda dapat mengabaikan email ini."
	regards := "Hormat Kami,"

	if lang == "en" {
		title = "Verify Your Email"
		greeting = fmt.Sprintf("Hello %s,", name)
		desc1 = fmt.Sprintf("Thank you for registering at %s. Please click the button below to verify your email address:", appName)
		btnLabel = "Verify Email"
		desc2 = "This link is valid for 24 hours."
		desc3 = "If you did not create this account, you can safely ignore this email."
		regards = "Best Regards,"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>%s</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			margin: 0;
			padding: 0;
			background-color: #f7f7f7;
			color: #333;
			text-align: center;
		}
		.container {
			width: 100%%;
			max-width: 600px;
			margin: 0 auto;
			background-color: #fff;
			padding: 20px;
			border-radius: 8px;
			box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
		}
		h1 { color: #18181B; }
		.verify-button {
			display: inline-block;
			background-color: #18181B;
			color: white;
			padding: 12px 20px;
			text-decoration: none;
			border-radius: 5px;
			font-weight: bold;
			margin-top: 10px;
		}
		.footer {
			margin-top: 20px;
			font-size: 12px;
			color: #888;
		}
		p { font-size: 14px; }
	</style>
</head>
<body>
	<div class="container">
		<h1>%s</h1>
		<p>%s</p>
		<p>%s</p>
		<a href="%s" style="color:white!important" class="verify-button">%s</a>
		<p>%s</p>
		<p>%s</p>
		<div class="footer">
			<p><strong>%s</strong></p>
			<p><strong>%s</strong></p>
		</div>
	</div>
</body>
</html>`, title, title, greeting, desc1, verifyLink, btnLabel, desc2, desc3, regards, appName)
}

// InviteEmailBody generates the HTML body for an admin invitation email.
func InviteEmailBody(appName, lang, email, inviteLink string) string {
	lang = strings.ToLower(lang)

	title := "Undangan Bergabung"
	greeting := fmt.Sprintf("Halo %s,", email)
	desc1 := fmt.Sprintf("Anda telah diundang untuk bergabung dengan di %s. Silakan klik tombol di bawah ini untuk menerima undangan dan mengatur kata sandi Anda:", appName)
	btnLabel := "Terima Undangan"
	desc2 := "Undangan ini berlaku selama 24 jam."
	desc3 := "Jika Anda tidak mengenal undangan ini, Anda dapat mengabaikan email ini."
	regards := "Hormat Kami,"

	if lang == "en" {
		title = "Invitation to Join"
		greeting = fmt.Sprintf("Hello %s,", email)
		desc1 = fmt.Sprintf("You have been invited to join on %s. Please click the button below to accept the invitation and set up your password:", appName)
		btnLabel = "Accept Invitation"
		desc2 = "This invitation is valid for 24 hours."
		desc3 = "If you do not recognize this invitation, you can safely ignore this email."
		regards = "Best Regards,"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>%s</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			margin: 0;
			padding: 0;
			background-color: #f7f7f7;
			color: #333;
			text-align: center;
		}
		.container {
			width: 100%%;
			max-width: 600px;
			margin: 0 auto;
			background-color: #fff;
			padding: 20px;
			border-radius: 8px;
			box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
		}
		h1 { color: #18181B; }
		.invite-button {
			display: inline-block;
			background-color: #18181B;
			color: white;
			padding: 12px 20px;
			text-decoration: none;
			border-radius: 5px;
			font-weight: bold;
			margin-top: 10px;
		}
		.footer {
			margin-top: 20px;
			font-size: 12px;
			color: #888;
		}
		p { font-size: 14px; }
	</style>
</head>
<body>
	<div class="container">
		<h1>%s</h1>
		<p>%s</p>
		<p>%s</p>
		<a href="%s" style="color:white!important" class="invite-button">%s</a>
		<p>%s</p>
		<p>%s</p>
		<div class="footer">
			<p><strong>%s</strong></p>
			<p><strong>%s</strong></p>
		</div>
	</div>
</body>
</html>`, title, title, greeting, desc1, inviteLink, btnLabel, desc2, desc3, regards, appName)
}

// SecurityAlertBody generates the HTML body for a security alert email.
func SecurityAlertBody(appName, lang, name, event string) string {
	lang = strings.ToLower(lang)

	title := "Peringatan Keamanan"
	greeting := fmt.Sprintf("Halo %s,", name)
	desc1 := "Sistem kami mendeteksi aktivitas mencurigakan pada akun Anda. Seseorang mungkin mencoba menggunakan token sesi yang sudah tidak berlaku."
	desc2 := "Sebagai langkah pencegahan, kami telah membatalkan seluruh sesi aktif Anda. Anda perlu login kembali untuk melanjutkan."
	desc3 := "Jika ini bukan Anda, segera ganti kata sandi Anda dan hubungi tim bantuan kami."
	regards := "Hormat Kami,"

	if lang == "en" {
		title = "Security Alert"
		greeting = fmt.Sprintf("Hello %s,", name)
		desc1 = "Our system detected suspicious activity on your account. Someone might be trying to use an invalid session token."
		desc2 = "As a precaution, we have invalidated all your active sessions. You will need to log in again to continue."
		desc3 = "If this wasn't you, please change your password immediately and contact our support team."
		regards = "Best Regards,"
	}

	return fmt.Sprintf(`<!DOCTYPE html>
<html>
<head>
	<meta charset="UTF-8">
	<title>%s</title>
	<style>
		body {
			font-family: Arial, sans-serif;
			margin: 0;
			padding: 0;
			background-color: #f7f7f7;
			color: #333;
			text-align: center;
		}
		.container {
			width: 100%%;
			max-width: 600px;
			margin: 0 auto;
			background-color: #fff;
			padding: 20px;
			border-radius: 8px;
			box-shadow: 0 2px 10px rgba(0, 0, 0, 0.1);
		}
		h1 { color: #dc2626; }
		.footer {
			margin-top: 20px;
			font-size: 12px;
			color: #888;
		}
		p { font-size: 14px; line-height: 1.5; }
	</style>
</head>
<body>
	<div class="container">
		<h1 style="color: #dc2626;">%s</h1>
		<p><strong>%s</strong></p>
		<p>%s</p>
		<p>%s</p>
		<p>%s</p>
		<div class="footer">
			<p><strong>%s</strong></p>
			<p><strong>%s</strong></p>
		</div>
	</div>
</body>
</html>`, title, title, greeting, desc1, desc2, desc3, regards, appName)
}
