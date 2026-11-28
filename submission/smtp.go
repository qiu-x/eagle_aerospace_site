package submission

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/tls"
	"encoding/hex"
	"errors"
	"fmt"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/smtp"
	"strings"
	"time"
)

// TLSMode selects how the SMTP connection is encrypted. Plaintext is never
// allowed: credentials and submissions always travel over TLS.
type TLSMode string

const (
	// TLSAuto picks TLSImplicit for port 465 and TLSStartTLS otherwise.
	TLSAuto TLSMode = "auto"
	// TLSImplicit is TLS from the first byte (SMTPS, usually port 465).
	TLSImplicit TLSMode = "implicit"
	// TLSStartTLS upgrades a plain connection with STARTTLS (usually port 587).
	// The send fails if the server does not offer STARTTLS.
	TLSStartTLS TLSMode = "starttls"
)

const (
	defaultDialTimeout = 10 * time.Second
	// defaultSendTimeout bounds the whole exchange (dial to QUIT). It stays
	// below the HTTP server's 30 s WriteTimeout for the synchronous fallback.
	defaultSendTimeout = 20 * time.Second
)

var (
	errNoSTARTTLS = errors.New("smtp: server does not offer STARTTLS; refusing to send in plaintext")
	errNoAuth     = errors.New("smtp: server does not offer AUTH")
)

type SMTPConfig struct {
	Addr string // host:port
	User string
	Pass string
	From string
	To   string

	TLS         TLSMode
	DialTimeout time.Duration
	SendTimeout time.Duration

	// TLSConfig overrides the client TLS settings (tests use it for a custom
	// root CA). ServerName and MinVersion are always enforced on top of it.
	TLSConfig *tls.Config
}

// ParseTLSMode validates a -smtp-tls flag value.
func ParseTLSMode(s string) (TLSMode, error) {
	switch m := TLSMode(strings.ToLower(strings.TrimSpace(s))); m {
	case "", TLSAuto:
		return TLSAuto, nil
	case TLSImplicit, TLSStartTLS:
		return m, nil
	default:
		return "", fmt.Errorf("unknown smtp tls mode %q (want auto, implicit or starttls)", s)
	}
}

// resolveMode turns TLSAuto into a concrete mode based on the port.
func resolveMode(m TLSMode, port string) TLSMode {
	switch m {
	case TLSImplicit, TLSStartTLS:
		return m
	case TLSAuto:
	}
	if port == "465" {
		return TLSImplicit
	}
	return TLSStartTLS
}

func (c *SMTPConfig) tlsConfig(host string) *tls.Config {
	var cfg *tls.Config
	if c.TLSConfig != nil {
		cfg = c.TLSConfig.Clone()
	} else {
		cfg = &tls.Config{MinVersion: tls.VersionTLS12}
	}
	cfg.ServerName = host
	cfg.MinVersion = tls.VersionTLS12
	return cfg
}

func durationOr(d, def time.Duration) time.Duration {
	if d > 0 {
		return d
	}
	return def
}

// sendSMTP delivers one submission. The whole exchange is bounded by
// SendTimeout and by ctx, whichever ends first.
func sendSMTP(ctx context.Context, c *SMTPConfig, sub Submission) error {
	if c.From == "" || c.To == "" {
		return errors.New("smtp: from and to are required")
	}
	host, port, err := net.SplitHostPort(c.Addr)
	if err != nil {
		return fmt.Errorf("smtp: bad address %q: %w", c.Addr, err)
	}

	ctx, cancel := context.WithTimeout(ctx, durationOr(c.SendTimeout, defaultSendTimeout))
	defer cancel()

	mode := resolveMode(c.TLS, port)
	tlsCfg := c.tlsConfig(host)
	conn, err := dial(ctx, c.Addr, mode, durationOr(c.DialTimeout, defaultDialTimeout), tlsCfg)
	if err != nil {
		return err
	}
	// Every read/write after this point is bounded by the overall deadline.
	deadline, _ := ctx.Deadline()
	if err = conn.SetDeadline(deadline); err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp: set deadline: %w", err)
	}

	client, err := smtp.NewClient(conn, host)
	if err != nil {
		_ = conn.Close()
		return fmt.Errorf("smtp: greeting: %w", err)
	}
	defer func() { _ = client.Close() }()

	if err = client.Hello(heloName(c.From)); err != nil {
		return fmt.Errorf("smtp: hello: %w", err)
	}
	if mode == TLSStartTLS {
		if ok, _ := client.Extension("STARTTLS"); !ok {
			return errNoSTARTTLS
		}
		if err = client.StartTLS(tlsCfg); err != nil {
			return fmt.Errorf("smtp: starttls: %w", err)
		}
	}
	if c.User != "" {
		if ok, _ := client.Extension("AUTH"); !ok {
			return errNoAuth
		}
		if err = client.Auth(smtp.PlainAuth("", c.User, c.Pass, host)); err != nil {
			return fmt.Errorf("smtp: auth: %w", err)
		}
	}

	msg, err := buildMessage(c.From, c.To, sub, newMessageID(c.From))
	if err != nil {
		return err
	}
	return deliver(client, c.From, c.To, msg)
}

func dial(ctx context.Context, addr string, mode TLSMode, timeout time.Duration, tlsCfg *tls.Config) (net.Conn, error) {
	d := &net.Dialer{Timeout: timeout}
	if mode == TLSImplicit {
		conn, err := (&tls.Dialer{NetDialer: d, Config: tlsCfg}).DialContext(ctx, "tcp", addr)
		if err != nil {
			return nil, fmt.Errorf("smtp: tls dial %s: %w", addr, err)
		}
		return conn, nil
	}
	conn, err := d.DialContext(ctx, "tcp", addr)
	if err != nil {
		return nil, fmt.Errorf("smtp: dial %s: %w", addr, err)
	}
	return conn, nil
}

func deliver(client *smtp.Client, from, to string, msg []byte) error {
	if err := client.Mail(from); err != nil {
		return fmt.Errorf("smtp: mail from: %w", err)
	}
	if err := client.Rcpt(to); err != nil {
		return fmt.Errorf("smtp: rcpt to: %w", err)
	}
	w, err := client.Data()
	if err != nil {
		return fmt.Errorf("smtp: data: %w", err)
	}
	if _, err = w.Write(msg); err != nil {
		_ = w.Close()
		return fmt.Errorf("smtp: write body: %w", err)
	}
	if err = w.Close(); err != nil {
		return fmt.Errorf("smtp: end data: %w", err)
	}
	if err = client.Quit(); err != nil {
		return fmt.Errorf("smtp: quit: %w", err)
	}
	return nil
}

// domainOf returns the part after "@", or "localhost".
func domainOf(addr string) string {
	if i := strings.LastIndexByte(addr, '@'); i >= 0 && i < len(addr)-1 {
		return addr[i+1:]
	}
	return "localhost"
}

func heloName(from string) string { return domainOf(from) }

func newMessageID(from string) string {
	var b [8]byte
	_, _ = rand.Read(b[:])
	return fmt.Sprintf("<%d.%s@%s>", time.Now().UnixNano(), hex.EncodeToString(b[:]), domainOf(from))
}

// headerSafe strips CR and LF so a value can never start a new header line.
var headerSafe = strings.NewReplacer("\r", "", "\n", "")

func buildMessage(from, to string, sub Submission, messageID string) ([]byte, error) {
	var b bytes.Buffer
	subject := fmt.Sprintf("Eagle: contact (%s) - %s", sub.Lang, sub.Topic)

	header := func(k, v string) { fmt.Fprintf(&b, "%s: %s\r\n", k, headerSafe.Replace(v)) }
	header("From", from)
	header("To", to)
	header("Reply-To", sub.Email)
	header("Subject", mime.BEncoding.Encode("utf-8", subject))
	header("Date", sub.ReceivedAt.Format(time.RFC1123Z))
	header("Message-ID", messageID)
	header("MIME-Version", "1.0")
	header("Content-Type", "text/plain; charset=utf-8")
	header("Content-Transfer-Encoding", "quoted-printable")
	b.WriteString("\r\n")

	qp := quotedprintable.NewWriter(&b)
	fmt.Fprintf(qp, "Eagle Aerospace - new contact submission\r\n\r\n")
	fmt.Fprintf(qp, "Lang:    %s\r\n", sub.Lang)
	fmt.Fprintf(qp, "Time:    %s\r\n", sub.ReceivedAt.UTC().Format(time.RFC3339))
	fmt.Fprintf(qp, "Name:    %s\r\n", sub.Name)
	fmt.Fprintf(qp, "Org:     %s\r\n", sub.Org)
	fmt.Fprintf(qp, "Email:   %s\r\n", sub.Email)
	fmt.Fprintf(qp, "Phone:   %s\r\n", sub.Phone)
	fmt.Fprintf(qp, "Topic:   %s\r\n\r\n", sub.Topic)
	fmt.Fprintf(qp, "Message:\r\n%s\r\n", sub.Message)
	if err := qp.Close(); err != nil {
		return nil, fmt.Errorf("smtp: encode body: %w", err)
	}
	return b.Bytes(), nil
}
