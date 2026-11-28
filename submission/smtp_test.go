package submission

import (
	"bytes"
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/base64"
	"errors"
	"io"
	"math/big"
	"mime"
	"mime/quotedprintable"
	"net"
	"net/mail"
	"net/textproto"
	"strings"
	"sync"
	"testing"
	"time"
)

// ---------- fixtures ----------

func testSubmission() Submission {
	return Submission{
		ReceivedAt: time.Date(2026, 11, 28, 12, 0, 0, 0, time.UTC),
		Lang:       "pl",
		Name:       "Jan Kowalski",
		Org:        "OSP Zalesie",
		Email:      "jan@example.com",
		Phone:      "+48 600 000 000",
		Topic:      "Zapytanie o\u00a0konkretną platformę",
		Message:    "Dzień dobry,\nproszę o\u00a0kontakt w sprawie drona Halny.\n.\nkropka wyżej",
	}
}

// testCert returns a self-signed certificate for 127.0.0.1 and a pool trusting it.
func testCert(t *testing.T) (tls.Certificate, *x509.CertPool) {
	t.Helper()
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber:          big.NewInt(1),
		Subject:               pkix.Name{CommonName: "fake-smtp"},
		IPAddresses:           []net.IP{net.IPv4(127, 0, 0, 1)},
		NotBefore:             time.Now().Add(-time.Hour),
		NotAfter:              time.Now().Add(time.Hour),
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageCertSign,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		BasicConstraintsValid: true,
		IsCA:                  true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	leaf, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	pool := x509.NewCertPool()
	pool.AddCert(leaf)
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, pool
}

type serverMode int

const (
	modeImplicit serverMode = iota // TLS from the first byte
	modeStartTLS                   // plain, offers STARTTLS
	modePlain                      // plain, never offers STARTTLS
	modeHang                       // accepts and never speaks
)

// fakeSMTP is a minimal in-process SMTP server that records what it receives.
type fakeSMTP struct {
	addr string
	pool *x509.CertPool

	mu       sync.Mutex
	authLine string // decoded AUTH PLAIN payload
	authSeen bool
	mailFrom string
	rcptTo   string
	data     []byte
	done     chan struct{}
}

func startFakeSMTP(t *testing.T, mode serverMode) *fakeSMTP {
	t.Helper()
	cert, pool := testCert(t)
	tlsCfg := &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS12}

	var lc net.ListenConfig
	ln, err := lc.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	if mode == modeImplicit {
		ln = tls.NewListener(ln, tlsCfg)
	}
	f := &fakeSMTP{addr: ln.Addr().String(), pool: pool, done: make(chan struct{})}
	t.Cleanup(func() { _ = ln.Close() })

	go func() {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		defer func() { _ = conn.Close() }()
		if mode == modeHang {
			<-t.Context().Done()
			return
		}
		f.serve(conn, mode, tlsCfg)
	}()
	return f
}

func (f *fakeSMTP) serve(conn net.Conn, mode serverMode, tlsCfg *tls.Config) {
	defer close(f.done)
	_ = conn.SetDeadline(time.Now().Add(5 * time.Second))
	tp := textproto.NewConn(conn)
	secure := mode == modeImplicit
	_ = tp.PrintfLine("220 fake ESMTP")
	for {
		line, err := tp.ReadLine()
		if err != nil {
			return
		}
		verb := strings.ToUpper(strings.SplitN(line, " ", 2)[0])
		switch verb {
		case "EHLO", "HELO":
			_ = tp.PrintfLine("250-fake")
			if mode == modeStartTLS && !secure {
				_ = tp.PrintfLine("250-STARTTLS")
			}
			_ = tp.PrintfLine("250 AUTH PLAIN")
		case "STARTTLS":
			_ = tp.PrintfLine("220 go ahead")
			tc := tls.Server(conn, tlsCfg)
			if tc.Handshake() != nil {
				return
			}
			conn, tp, secure = tc, textproto.NewConn(tc), true
		case "AUTH":
			fields := strings.Fields(line)
			raw, _ := base64.StdEncoding.DecodeString(fields[len(fields)-1])
			f.mu.Lock()
			f.authSeen, f.authLine = true, string(raw)
			f.mu.Unlock()
			_ = tp.PrintfLine("235 ok")
		case "MAIL":
			f.mu.Lock()
			f.mailFrom = line
			f.mu.Unlock()
			_ = tp.PrintfLine("250 ok")
		case "RCPT":
			f.mu.Lock()
			f.rcptTo = line
			f.mu.Unlock()
			_ = tp.PrintfLine("250 ok")
		case "DATA":
			_ = tp.PrintfLine("354 go")
			body, err := tp.ReadDotBytes()
			if err != nil {
				return
			}
			f.mu.Lock()
			f.data = body
			f.mu.Unlock()
			_ = tp.PrintfLine("250 queued")
		case "QUIT":
			_ = tp.PrintfLine("221 bye")
			return
		default:
			_ = tp.PrintfLine("250 ok")
		}
	}
}

func (f *fakeSMTP) config(mode TLSMode) *SMTPConfig {
	return &SMTPConfig{
		Addr:        f.addr,
		User:        "biuro@eagleaero.space",
		Pass:        "test-secret",
		From:        "biuro@eagleaero.space",
		To:          "biuro@eagleaero.space",
		TLS:         mode,
		SendTimeout: 5 * time.Second,
		TLSConfig:   &tls.Config{RootCAs: f.pool, MinVersion: tls.VersionTLS12},
	}
}

// ---------- sendSMTP ----------

func TestSendSMTPOverTLS(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name   string
		server serverMode
		mode   TLSMode
	}{
		{"implicit", modeImplicit, TLSImplicit},
		{"starttls", modeStartTLS, TLSStartTLS},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			srv := startFakeSMTP(t, tc.server)
			if err := sendSMTP(t.Context(), srv.config(tc.mode), testSubmission()); err != nil {
				t.Fatalf("sendSMTP: %v", err)
			}
			<-srv.done
			srv.mu.Lock()
			defer srv.mu.Unlock()
			if want := "\x00biuro@eagleaero.space\x00test-secret"; srv.authLine != want {
				t.Errorf("auth payload = %q, want %q", srv.authLine, want)
			}
			if !strings.Contains(srv.mailFrom, "<biuro@eagleaero.space>") || !strings.Contains(srv.rcptTo, "<biuro@eagleaero.space>") {
				t.Errorf("envelope = %q / %q", srv.mailFrom, srv.rcptTo)
			}
			msg, err := mail.ReadMessage(bytes.NewReader(srv.data))
			if err != nil {
				t.Fatalf("parse delivered message: %v", err)
			}
			body := decodeQP(t, msg.Body)
			if !strings.Contains(body, "proszę o\u00a0kontakt w sprawie drona Halny") {
				t.Errorf("body lost the message text:\n%s", body)
			}
			// The fake server's ReadDotBytes turns CRLF into LF and un-stuffs dots.
			if !strings.Contains(strings.ReplaceAll(body, "\r\n", "\n"), "\n.\nkropka") {
				t.Errorf("lone dot line not preserved (dot-stuffing):\n%q", body)
			}
		})
	}
}

func TestSendSMTPRefusesPlaintext(t *testing.T) {
	t.Parallel()
	srv := startFakeSMTP(t, modePlain)
	err := sendSMTP(t.Context(), srv.config(TLSStartTLS), testSubmission())
	if !errors.Is(err, errNoSTARTTLS) {
		t.Fatalf("err = %v, want errNoSTARTTLS", err)
	}
	srv.mu.Lock()
	defer srv.mu.Unlock()
	if srv.authSeen || srv.data != nil {
		t.Errorf("credentials or data sent without TLS (auth=%v, data=%d bytes)", srv.authSeen, len(srv.data))
	}
}

func TestSendSMTPTimeout(t *testing.T) {
	t.Parallel()
	srv := startFakeSMTP(t, modeHang)
	cfg := srv.config(TLSStartTLS)
	cfg.SendTimeout = 300 * time.Millisecond
	start := time.Now()
	err := sendSMTP(t.Context(), cfg, testSubmission())
	if err == nil {
		t.Fatal("expected a timeout error from a silent server")
	}
	if took := time.Since(start); took > 3*time.Second {
		t.Errorf("send took %v, timeout not enforced", took)
	}
}

func TestResolveMode(t *testing.T) {
	t.Parallel()
	cases := []struct {
		mode TLSMode
		port string
		want TLSMode
	}{
		{TLSAuto, "465", TLSImplicit},
		{TLSAuto, "587", TLSStartTLS},
		{TLSAuto, "25", TLSStartTLS},
		{TLSStartTLS, "465", TLSStartTLS},
		{TLSImplicit, "587", TLSImplicit},
	}
	for _, c := range cases {
		if got := resolveMode(c.mode, c.port); got != c.want {
			t.Errorf("resolveMode(%s, %s) = %s, want %s", c.mode, c.port, got, c.want)
		}
	}
}

func TestParseTLSMode(t *testing.T) {
	t.Parallel()
	for in, want := range map[string]TLSMode{"": TLSAuto, "auto": TLSAuto, "IMPLICIT": TLSImplicit, " starttls ": TLSStartTLS} {
		got, err := ParseTLSMode(in)
		if err != nil || got != want {
			t.Errorf("ParseTLSMode(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := ParseTLSMode("none"); err == nil {
		t.Error("ParseTLSMode(none) should fail: plaintext is not an option")
	}
}

// ---------- buildMessage ----------

func decodeQP(t *testing.T, r io.Reader) string {
	t.Helper()
	b, err := io.ReadAll(quotedprintable.NewReader(r))
	if err != nil {
		t.Fatalf("decode quoted-printable: %v", err)
	}
	return string(b)
}

func TestBuildMessageHeaders(t *testing.T) {
	t.Parallel()
	raw, err := buildMessage("biuro@eagleaero.space", "biuro@eagleaero.space", testSubmission(), "<1.abc@eagleaero.space>")
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("message does not parse: %v\n%s", err, raw)
	}
	h := msg.Header
	for k, want := range map[string]string{
		"From":                      "biuro@eagleaero.space",
		"To":                        "biuro@eagleaero.space",
		"Reply-To":                  "jan@example.com",
		"Message-Id":                "<1.abc@eagleaero.space>",
		"Mime-Version":              "1.0",
		"Content-Type":              "text/plain; charset=utf-8",
		"Content-Transfer-Encoding": "quoted-printable",
		"Date":                      "Sat, 28 Nov 2026 12:00:00 +0000",
	} {
		if got := h.Get(k); got != want {
			t.Errorf("%s = %q, want %q", k, got, want)
		}
	}
	rawSubject := h.Get("Subject")
	if !strings.HasPrefix(rawSubject, "=?utf-8?b?") {
		t.Errorf("subject not RFC 2047 encoded: %q", rawSubject)
	}
	subject, err := new(mime.WordDecoder).DecodeHeader(rawSubject)
	if err != nil {
		t.Fatal(err)
	}
	if want := "Eagle: contact (pl) - Zapytanie o\u00a0konkretną platformę"; subject != want {
		t.Errorf("subject = %q, want %q", subject, want)
	}
	for _, line := range bytes.Split(raw, []byte("\r\n")) {
		if len(line) > 998 {
			t.Errorf("line longer than RFC 5322 limit: %d bytes", len(line))
		}
	}
}

func TestBuildMessageNoHeaderInjection(t *testing.T) {
	t.Parallel()
	sub := testSubmission()
	sub.Email = "jan@example.com\r\nBcc: victim@example.org"
	sub.Topic = "Inne\r\nBcc: victim@example.org"
	sub.Name = "Jan\r\nX-Evil: 1"
	sub.Message = "line\r\n\r\nBcc: victim@example.org\r\n"
	raw, err := buildMessage("biuro@eagleaero.space", "biuro@eagleaero.space", sub, "<1@x>")
	if err != nil {
		t.Fatal(err)
	}
	msg, err := mail.ReadMessage(bytes.NewReader(raw))
	if err != nil {
		t.Fatalf("message does not parse: %v", err)
	}
	if got := msg.Header.Get("Bcc"); got != "" {
		t.Errorf("injected Bcc header: %q", got)
	}
	if got := msg.Header.Get("X-Evil"); got != "" {
		t.Errorf("injected X-Evil header: %q", got)
	}
	if got := msg.Header.Get("Reply-To"); strings.ContainsAny(got, "\r\n") {
		t.Errorf("Reply-To kept a line break: %q", got)
	}
}

// ---------- Sink ----------

func TestSinkSendsInBackgroundAfterFileWrite(t *testing.T) {
	t.Parallel()
	sink := New(&SMTPConfig{Addr: "smtp.invalid:465", From: "a@b", To: "a@b"}, t.TempDir()+"/sub.jsonl", nil)
	release := make(chan struct{})
	var calls int
	var mu sync.Mutex
	sink.send = func(_ context.Context, _ *SMTPConfig, _ Submission) error {
		<-release
		mu.Lock()
		calls++
		mu.Unlock()
		return errors.New("mail server down")
	}

	if err := sink.Submit(testSubmission()); err != nil {
		t.Fatalf("Submit must succeed once the file is written, got %v", err)
	}
	close(release)
	if err := sink.Close(t.Context()); err != nil {
		t.Fatal(err)
	}
	mu.Lock()
	defer mu.Unlock()
	if calls != 1 {
		t.Errorf("send called %d times, want 1", calls)
	}
}

func TestSinkFallsBackToSyncSendWithoutFile(t *testing.T) {
	t.Parallel()
	badPath := t.TempDir() + "/missing-dir/sub.jsonl"
	for _, tc := range []struct {
		name    string
		sendErr error
		wantErr bool
	}{
		{"mail ok", nil, false},
		{"mail fails", errors.New("boom"), true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			sink := New(&SMTPConfig{Addr: "smtp.invalid:465", From: "a@b", To: "a@b"}, badPath, nil)
			sink.send = func(context.Context, *SMTPConfig, Submission) error { return tc.sendErr }
			err := sink.Submit(testSubmission())
			if (err != nil) != tc.wantErr {
				t.Errorf("Submit err = %v, wantErr %v", err, tc.wantErr)
			}
		})
	}
}

func TestSinkFileOnly(t *testing.T) {
	t.Parallel()
	sink := New(nil, t.TempDir()+"/sub.jsonl", nil)
	if err := sink.Submit(testSubmission()); err != nil {
		t.Fatalf("file-only Submit: %v", err)
	}
}
