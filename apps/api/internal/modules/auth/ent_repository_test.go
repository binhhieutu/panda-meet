package auth

import (
	"context"
	"errors"
	"testing"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/google/uuid"
)

func TestEntRepositoryFindUserByWorkspaceEmailMapsUser(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	workspaceID := uuid.New()
	userID := uuid.New()

	mock.ExpectQuery(`SELECT (.+) FROM "users" WHERE .+"workspace_id".+ AND .+"email".+`).
		WithArgs(workspaceID, "alice@panda.test").
		WillReturnRows(expectUserRows().AddRow(
			userID, workspaceID, "alice@panda.test", "hash", "Alice Panda", nil, "owner", true, entTestNow,
		))

	got, err := repo.FindUserByWorkspaceEmail(context.Background(), workspaceID, "alice@panda.test")
	if err != nil {
		t.Fatalf("FindUserByWorkspaceEmail() error = %v", err)
	}
	want := User{ID: userID, WorkspaceID: workspaceID, Email: "alice@panda.test", DisplayName: "Alice Panda", PasswordHash: "hash", Role: "owner", Active: true}
	if got != want {
		t.Fatalf("FindUserByWorkspaceEmail() = %#v, want %#v", got, want)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryFindUserByIDMapsMissingUser(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	userID := uuid.New()

	mock.ExpectQuery(`SELECT (.+) FROM "users" WHERE .+"id".+`).
		WithArgs(userID).
		WillReturnRows(expectUserRows())

	if _, err := repo.FindUserByID(context.Background(), userID); !errors.Is(err, ErrUserNotFound) {
		t.Fatalf("FindUserByID() error = %v, want %v", err, ErrUserNotFound)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryCreateAndFindRefreshToken(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()
	userID := uuid.New()
	create := RefreshTokenCreate{UserID: userID, TokenHash: "hashed-refresh-token", ExpiresAt: entTestExpiresAt}

	mock.ExpectExec(`INSERT INTO "refresh_tokens"`).
		WithArgs(create.TokenHash, create.ExpiresAt, sqlmock.AnyArg(), create.UserID, sqlmock.AnyArg()).
		WillReturnResult(sqlmock.NewResult(0, 1))

	created, err := repo.CreateRefreshToken(context.Background(), create)
	if err != nil {
		t.Fatalf("CreateRefreshToken() error = %v", err)
	}
	if created.ID == uuid.Nil || created.UserID != userID || created.TokenHash != create.TokenHash || !created.ExpiresAt.Equal(create.ExpiresAt) {
		t.Fatalf("CreateRefreshToken() = %#v, want token projection for created row", created)
	}
	if created.TokenHash == "raw-refresh-token" {
		t.Fatal("CreateRefreshToken() exposed raw refresh token")
	}

	mock.ExpectQuery(`SELECT (.+) FROM "refresh_tokens" WHERE .+"token_hash".+`).
		WithArgs(create.TokenHash).
		WillReturnRows(expectRefreshTokenRows().AddRow(created.ID, userID, create.TokenHash, create.ExpiresAt, nil, nil, entTestNow))

	found, err := repo.FindRefreshTokenByHash(context.Background(), create.TokenHash)
	if err != nil {
		t.Fatalf("FindRefreshTokenByHash() error = %v", err)
	}
	if found != created {
		t.Fatalf("FindRefreshTokenByHash() = %#v, want %#v", found, created)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}

func TestEntRepositoryFindRefreshTokenByHashMapsMissingToken(t *testing.T) {
	repo, mock, cleanup := newEntRepositoryTest(t)
	defer cleanup()

	mock.ExpectQuery(`SELECT (.+) FROM "refresh_tokens" WHERE .+"token_hash".+`).
		WithArgs("missing-hash").
		WillReturnRows(expectRefreshTokenRows())

	if _, err := repo.FindRefreshTokenByHash(context.Background(), "missing-hash"); !errors.Is(err, ErrInvalidRefreshToken) {
		t.Fatalf("FindRefreshTokenByHash() error = %v, want %v", err, ErrInvalidRefreshToken)
	}
	if err := mock.ExpectationsWereMet(); err != nil {
		t.Fatalf("sql mock expectations: %v", err)
	}
}
