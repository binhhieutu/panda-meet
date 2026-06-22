package auth

import (
	"context"
	"fmt"
	"time"

	"github.com/binhhieutu/panda-meet/apps/api/ent"
	entrefreshtoken "github.com/binhhieutu/panda-meet/apps/api/ent/refreshtoken"
	entuser "github.com/binhhieutu/panda-meet/apps/api/ent/user"
	"github.com/google/uuid"
)

// EntRepository persists auth users and refresh tokens with Ent.
type EntRepository struct {
	client *ent.Client
}

// NewEntRepository creates an Ent-backed auth repository.
func NewEntRepository(client *ent.Client) *EntRepository {
	return &EntRepository{client: client}
}

// FindUserByWorkspaceEmail returns a workspace-scoped auth user projection.
func (r *EntRepository) FindUserByWorkspaceEmail(ctx context.Context, workspaceID uuid.UUID, email string) (User, error) {
	user, err := r.client.User.Query().
		Where(entuser.WorkspaceID(workspaceID), entuser.Email(email)).
		Only(ctx)
	if err != nil {
		return User{}, mapUserLookupError(err)
	}
	return mapEntUser(user), nil
}

// FindUserByID returns an auth user projection by primary key.
func (r *EntRepository) FindUserByID(ctx context.Context, userID uuid.UUID) (User, error) {
	user, err := r.client.User.Get(ctx, userID)
	if err != nil {
		return User{}, mapUserLookupError(err)
	}
	return mapEntUser(user), nil
}

// CreateRefreshToken persists a refresh-token hash and returns its projection.
func (r *EntRepository) CreateRefreshToken(ctx context.Context, token RefreshTokenCreate) (RefreshToken, error) {
	created, err := r.client.RefreshToken.Create().
		SetUserID(token.UserID).
		SetTokenHash(token.TokenHash).
		SetExpiresAt(token.ExpiresAt).
		Save(ctx)
	if err != nil {
		return RefreshToken{}, err
	}
	return mapEntRefreshToken(created), nil
}

// FindRefreshTokenByHash returns a refresh-token projection by stored hash.
func (r *EntRepository) FindRefreshTokenByHash(ctx context.Context, tokenHash string) (RefreshToken, error) {
	token, err := r.client.RefreshToken.Query().
		Where(entrefreshtoken.TokenHash(tokenHash)).
		Only(ctx)
	if err != nil {
		return RefreshToken{}, mapRefreshTokenLookupError(err)
	}
	return mapEntRefreshToken(token), nil
}

// RotateRefreshToken atomically replaces an active refresh token.
func (r *EntRepository) RotateRefreshToken(ctx context.Context, currentTokenID uuid.UUID, replacement RefreshTokenCreate, revokedAt time.Time) (RefreshToken, error) {
	tx, err := r.client.Tx(ctx)
	if err != nil {
		return RefreshToken{}, err
	}
	committed := false
	defer rollbackUnlessCommitted(tx, &committed)

	if _, err := tx.RefreshToken.Query().
		Where(
			entrefreshtoken.ID(currentTokenID),
			entrefreshtoken.RevokedAtIsNil(),
			entrefreshtoken.ExpiresAtGT(revokedAt),
		).
		Only(ctx); err != nil {
		return RefreshToken{}, mapRefreshTokenLookupError(err)
	}

	created, err := tx.RefreshToken.Create().
		SetUserID(replacement.UserID).
		SetTokenHash(replacement.TokenHash).
		SetExpiresAt(replacement.ExpiresAt).
		Save(ctx)
	if err != nil {
		return RefreshToken{}, err
	}
	updated, err := tx.RefreshToken.Update().
		Where(
			entrefreshtoken.ID(currentTokenID),
			entrefreshtoken.RevokedAtIsNil(),
			entrefreshtoken.ExpiresAtGT(revokedAt),
		).
		SetRevokedAt(revokedAt).
		Save(ctx)
	if err != nil {
		return RefreshToken{}, mapRefreshTokenLookupError(err)
	}
	if updated != 1 {
		return RefreshToken{}, ErrInvalidRefreshToken
	}
	if err := tx.RefreshToken.UpdateOneID(currentTokenID).
		SetReplacedByTokenID(created.ID).
		Exec(ctx); err != nil {
		return RefreshToken{}, err
	}
	if err := tx.Commit(); err != nil {
		return RefreshToken{}, fmt.Errorf("commit refresh-token rotation: %w", err)
	}
	committed = true
	return mapEntRefreshToken(created), nil
}

// RevokeRefreshToken revokes an active refresh token for logout or replacement.
func (r *EntRepository) RevokeRefreshToken(ctx context.Context, id uuid.UUID, revokedAt time.Time, replacedByTokenID *uuid.UUID) error {
	update := r.client.RefreshToken.Update().
		Where(entrefreshtoken.ID(id), entrefreshtoken.RevokedAtIsNil()).
		SetRevokedAt(revokedAt).
		SetNillableReplacedByTokenID(replacedByTokenID)
	updated, err := update.Save(ctx)
	if err != nil {
		return mapRefreshTokenLookupError(err)
	}
	if updated != 1 {
		return ErrInvalidRefreshToken
	}
	return nil
}

// mapEntUser converts an Ent user row to the auth service projection.
func mapEntUser(user *ent.User) User {
	return User{
		ID:           user.ID,
		WorkspaceID:  user.WorkspaceID,
		Email:        user.Email,
		DisplayName:  user.DisplayName,
		PasswordHash: user.PasswordHash,
		Role:         string(user.Role),
		Active:       user.IsActive,
	}
}

// mapEntRefreshToken converts an Ent refresh-token row to the auth projection.
func mapEntRefreshToken(token *ent.RefreshToken) RefreshToken {
	return RefreshToken{
		ID:                token.ID,
		UserID:            token.UserID,
		TokenHash:         token.TokenHash,
		ExpiresAt:         token.ExpiresAt,
		RevokedAt:         token.RevokedAt,
		ReplacedByTokenID: token.ReplacedByTokenID,
	}
}

// mapUserLookupError maps Ent not-found errors to auth user errors.
func mapUserLookupError(err error) error {
	if ent.IsNotFound(err) {
		return ErrUserNotFound
	}
	return err
}

// mapRefreshTokenLookupError maps Ent not-found errors to refresh-token errors.
func mapRefreshTokenLookupError(err error) error {
	if ent.IsNotFound(err) {
		return ErrInvalidRefreshToken
	}
	return err
}

// rollbackUnlessCommitted rolls back an open transaction on early return.
func rollbackUnlessCommitted(tx *ent.Tx, committed *bool) {
	if !*committed {
		_ = tx.Rollback()
	}
}
