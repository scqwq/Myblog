package account

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"net"
	"net/smtp"
	"os"
	"strconv"
	"time"
)

type Mailer interface {
	SendCode(ctx context.Context, email, code string) error
}

type smtpMailer struct {
	host, address, email, password string
}

func SMTPFromEnv() (Mailer, error) {
	email, password := os.Getenv("BLOG_SMTP_EMAIL"), os.Getenv("BLOG_SMTP_PASSWORD")
	if email == "" && password == "" {
		return nil, nil
	}
	address, err := normalizeEmail(email)
	if err != nil || password == "" {
		return nil, errors.New("configure both BLOG_SMTP_EMAIL and BLOG_SMTP_PASSWORD")
	}
	host := os.Getenv("BLOG_SMTP_HOST")
	if host == "" {
		host = "smtp.qq.com"
	}
	port := os.Getenv("BLOG_SMTP_PORT")
	if port == "" {
		port = "465"
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return nil, errors.New("BLOG_SMTP_PORT must be an integer between 1 and 65535")
	}
	return &smtpMailer{host, net.JoinHostPort(host, port), address, password}, nil
}

func (m *smtpMailer) SendCode(ctx context.Context, email, code string) error {
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	dialer := tls.Dialer{Config: &tls.Config{ServerName: m.host, MinVersion: tls.VersionTLS12}}
	conn, err := dialer.DialContext(ctx, "tcp", m.address)
	if err != nil {
		return fmt.Errorf("connect to SMTP: %w", err)
	}
	defer conn.Close()
	stop := context.AfterFunc(ctx, func() { _ = conn.Close() })
	defer stop()
	deadline, _ := ctx.Deadline()
	if err := conn.SetDeadline(deadline); err != nil {
		return err
	}
	client, err := smtp.NewClient(conn, m.host)
	if err != nil {
		return err
	}
	defer client.Close()
	if err := client.Auth(smtp.PlainAuth("", m.email, m.password, m.host)); err != nil {
		return err
	}
	if err := client.Mail(m.email); err != nil {
		return err
	}
	if err := client.Rcpt(email); err != nil {
		return err
	}
	data, err := client.Data()
	if err != nil {
		return err
	}
	message := "From: " + m.email + "\r\nTo: " + email +
		"\r\nSubject: Myblog registration code\r\nMIME-Version: 1.0\r\n" +
		"Content-Type: text/plain; charset=UTF-8\r\n\r\nYour Myblog verification code is " + code +
		". It expires in 10 minutes.\r\n"
	if _, err := data.Write([]byte(message)); err != nil {
		return err
	}
	return data.Close()
}
