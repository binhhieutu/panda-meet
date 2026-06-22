package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

const usableRefreshTokenPredicate = `"revoked_at" IS NULL.+expires_at" >`

func TestEntRepositoryRotateRefreshTokenRevokesCurrentToken(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	currentID := uuid.New()
	userID := uuid.New()
	replacement := RefreshTokenCreate{UserID: userID, TokenHash: "replacement-hash", ExpiresAt: entTestExpiresAt}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT (.+) FROM "refresh_tokens" WHERE .+"id".+ AND .+`+usableRefreshTokenPredicate).
		WithArgs(currentID, entTestNow).
		WillReturnRows(expectRefreshTokenRows().AddRow(currentID, userID, "old-hash", entTestExpiresAt, nil, nil, entTestNow))
	mock.ExpectExec(`INSERT INTO "refresh_tokens"`).
		WithArgs(replacement.TokenHash, replacement.ExpiresAt, sqlmock.AnyArg(), replacement.UserID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE "refresh_tokens" SET "revoked_at".+`+usableRefreshTokenPredicate).
		WithArgs(entTestNow, currentID, entTestNow).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE "refresh_tokens" SET "replaced_by_token_id"`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE "refresh_tokens" SET "replaced_by_token_id"`).
		WithArgs(sqlmock.AnyArg(), sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectQuery(`SELECT (.+) FROM "refresh_tokens" WHERE "id" =`).
		WithArgs(currentID).
		WillReturnRows(expectRefreshTokenRows().AddRow(currentID, userID, "old-hash", entTestExpiresAt, entTestNow, nil, entTestNow))
	mock.ExpectCommit()

	got, err := repo.RotateRefreshToken(context.Background(), currentID, replacement, entTestNow)
	if err != nil {
		t.Fatalf("RotateRefreshToken() error = %v", err)
	}
	if got.ID == uuid.Nil || got.TokenHash != replacement.TokenHash || got.RevokedAt != nil {
		t.Fatalf("RotateRefreshToken() = %#v, want active replacement token", got)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryRotateRefreshTokenRollsBackForRevokedToken(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	currentID := uuid.New()
	replacement := RefreshTokenCreate{UserID: uuid.New(), TokenHash: "replacement-hash", ExpiresAt: entTestExpiresAt}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT (.+) FROM "refresh_tokens" WHERE .+"id".+ AND .+`+usableRefreshTokenPredicate).
		WithArgs(currentID, entTestNow).
		WillReturnRows(expectRefreshTokenRows())
	mock.ExpectRollback()

	_, err := repo.RotateRefreshToken(context.Background(), currentID, replacement, entTestNow)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("RotateRefreshToken() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryRotateRefreshTokenRollsBackForExpiredToken(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	currentID := uuid.New()
	replacement := RefreshTokenCreate{UserID: uuid.New(), TokenHash: "replacement-hash", ExpiresAt: entTestExpiresAt}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT (.+) FROM "refresh_tokens" WHERE .+"id".+ AND .+`+usableRefreshTokenPredicate).
		WithArgs(currentID, entTestNow).
		WillReturnRows(expectRefreshTokenRows())
	mock.ExpectRollback()

	_, err := repo.RotateRefreshToken(context.Background(), currentID, replacement, entTestNow)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("RotateRefreshToken() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryRotateRefreshTokenRollsBackWhenRevokeIsStale(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	currentID := uuid.New()
	userID := uuid.New()
	replacement := RefreshTokenCreate{UserID: userID, TokenHash: "replacement-hash", ExpiresAt: entTestExpiresAt}

	mock.ExpectBegin()
	mock.ExpectQuery(`SELECT (.+) FROM "refresh_tokens" WHERE .+"id".+ AND .+`+usableRefreshTokenPredicate).
		WithArgs(currentID, entTestNow).
		WillReturnRows(expectRefreshTokenRows().AddRow(currentID, userID, "old-hash", entTestExpiresAt, nil, nil, entTestNow))
	mock.ExpectExec(`INSERT INTO "refresh_tokens"`).
		WithArgs(replacement.TokenHash, replacement.ExpiresAt, sqlmock.AnyArg(), replacement.UserID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))
	mock.ExpectExec(`UPDATE "refresh_tokens" SET "revoked_at".+`+usableRefreshTokenPredicate).
		WithArgs(entTestNow, currentID, entTestNow).
		WillReturnResult(sqlmock.NewResult(0, 0))
	mock.ExpectRollback()

	_, err := repo.RotateRefreshToken(context.Background(), currentID, replacement, entTestNow)
	if !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("RotateRefreshToken() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryRevokeRefreshTokenRevokesActiveToken(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	tokenID := uuid.New()

	mock.ExpectExec(`UPDATE "refresh_tokens"`).
		WithArgs(entTestNow, tokenID).
		WillReturnResult(sqlmock.NewResult(0, 1))

	if err := repo.RevokeRefreshToken(context.Background(), tokenID, entTestNow, nil); err != nil {
		t.Fatalf("RevokeRefreshToken() error = %v", err)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryRevokeRefreshTokenMapsStaleToken(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	tokenID := uuid.New()

	mock.ExpectExec(`UPDATE "refresh_tokens"`).
		WithArgs(entTestNow, tokenID).
		WillReturnResult(sqlmock.NewResult(0, 0))

	if err := repo.RevokeRefreshToken(context.Background(), tokenID, entTestNow, nil); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("RevokeRefreshToken() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
