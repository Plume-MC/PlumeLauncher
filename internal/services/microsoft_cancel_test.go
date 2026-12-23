package services

import (
	"context"
	"testing"
)

func TestLoginMicrosoftContextCanceled(t *testing.T) {
	svc := &AccountService{DataRoot: t.TempDir()}
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	_, err := svc.LoginMicrosoftContext(ctx)
	se, ok := err.(*ServiceError)
	if !ok || se.Code != ErrCodeCancelled {
		t.Fatalf("want cancelled service error, got %v", err)
	}
}
