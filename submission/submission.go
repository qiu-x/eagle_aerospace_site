package submission

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"
)

// maxConcurrentSends caps background SMTP deliveries. A burst beyond it is
// not lost: the submission is already in the JSONL file, only the mail is
// skipped (and logged at ERROR).
const maxConcurrentSends = 4

type Submission struct {
	ReceivedAt time.Time `json:"received_at"`
	Lang       string    `json:"lang"`
	Name       string    `json:"name"`
	Org        string    `json:"org,omitempty"`
	Email      string    `json:"email"`
	Phone      string    `json:"phone,omitempty"`
	Topic      string    `json:"topic"`
	Message    string    `json:"message"`
}

// Sink stores contact submissions in a JSONL file and forwards them by mail.
//
// Delivery order: the file is written first, synchronously. When that
// succeeds the mail goes out in the background, so the visitor never waits
// for the mail server and an SMTP outage cannot lose a submission. When there
// is no file (or writing it failed) the mail is sent synchronously instead,
// because then it is the only copy.
type Sink struct {
	SMTP     *SMTPConfig
	FilePath string
	Logger   *slog.Logger

	send func(ctx context.Context, c *SMTPConfig, sub Submission) error
	sem  chan struct{}
	wg   sync.WaitGroup
}

func New(smtp *SMTPConfig, filePath string, logger *slog.Logger) *Sink {
	if logger == nil {
		logger = slog.Default()
	}
	if smtp != nil && smtp.Addr == "" {
		smtp = nil
	}
	return &Sink{
		SMTP:     smtp,
		FilePath: filePath,
		Logger:   logger,
		send:     sendSMTP,
		sem:      make(chan struct{}, maxConcurrentSends),
	}
}

func (s *Sink) Configured() bool {
	return s.SMTP != nil || s.FilePath != ""
}

// Submit persists sub. It returns nil when at least one backend accepted it
// (the file, or a synchronous mail when the file is unavailable).
func (s *Sink) Submit(sub Submission) error {
	if sub.ReceivedAt.IsZero() {
		sub.ReceivedAt = time.Now().UTC()
	}

	if s.FilePath == "" && s.SMTP == nil {
		return errors.New("no submission backend configured")
	}

	var fileErr error
	if s.FilePath != "" {
		fileErr = appendFile(s.FilePath, sub)
		if fileErr == nil {
			s.Logger.Info("submission written to file",
				slog.String("file", s.FilePath),
				slog.String("email", sub.Email))
		} else {
			s.Logger.Error("file write failed",
				slog.String("file", s.FilePath),
				slog.String("email", sub.Email),
				slog.Any("err", fileErr))
		}
	}
	fileOK := s.FilePath != "" && fileErr == nil

	if s.SMTP == nil {
		if fileErr != nil {
			return fmt.Errorf("file write failed: %w", fileErr)
		}
		return nil
	}
	if fileOK {
		s.sendInBackground(sub)
		return nil
	}

	smtpErr := s.sendLogged(context.Background(), sub)
	switch {
	case smtpErr == nil:
		return nil
	case fileErr != nil:
		return fmt.Errorf("file backup failed (%w) and smtp send failed: %w", fileErr, smtpErr)
	default:
		return fmt.Errorf("smtp send failed: %w", smtpErr)
	}
}

func (s *Sink) sendInBackground(sub Submission) {
	select {
	case s.sem <- struct{}{}:
	default:
		s.Logger.Error("smtp send skipped: too many deliveries in flight; submission is in the file only",
			slog.String("email", sub.Email),
			slog.String("file", s.FilePath))
		return
	}
	s.wg.Go(func() {
		defer func() { <-s.sem }()
		_ = s.sendLogged(context.Background(), sub)
	})
}

func (s *Sink) sendLogged(ctx context.Context, sub Submission) error {
	start := time.Now()
	err := s.send(ctx, s.SMTP, sub)
	if err != nil {
		s.Logger.Error("smtp send failed",
			slog.String("email", sub.Email),
			slog.String("smtp_addr", s.SMTP.Addr),
			slog.Duration("duration", time.Since(start)),
			slog.Any("err", err))
		return err
	}
	s.Logger.Info("submission sent via smtp",
		slog.String("email", sub.Email),
		slog.String("topic", sub.Topic),
		slog.Duration("duration", time.Since(start)))
	return nil
}

// Close waits for background deliveries to finish, or for ctx to expire.
func (s *Sink) Close(ctx context.Context) error {
	done := make(chan struct{})
	go func() {
		s.wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		return nil
	case <-ctx.Done():
		return fmt.Errorf("waiting for smtp deliveries: %w", ctx.Err())
	}
}
