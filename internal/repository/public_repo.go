package repository

import (
	"context"
	"fmt"
	"whatsapp-api/internal/provider"
	entity "whatsapp-api/model/entity"

	"github.com/jackc/pgx/v5"
)

const (
	findByAccountIDQuery = `
		SELECT account_id, user_id, account_name, account_alias, phone_number, sender_jid, session_data, connect_status, is_active, initiated_at, connected_at, disconnected_at, created_at, created_by, updated_at, deleted_at
		FROM whatsapp_accounts
		WHERE account_id = @account_id`
)

func (r *repo) FindByAccountID(ctx context.Context, id string) (*entity.Account, error) {
	params := pgx.NamedArgs{
		"account_id": id,
	}

	r.logger.Infofctx(provider.AppLog, ctx, "DB query FindByAccountID: account_id=%s", id)

	var account entity.Account
	if err := r.pool.QueryRow(ctx, findByAccountIDQuery, params).Scan(
		&account.AccountID,
		&account.UserID,
		&account.AccountName,
		&account.AccountAlias,
		&account.PhoneNumber,
		&account.SenderJID,
		&account.SessionData,
		&account.ConnectStatus,
		&account.IsActive,
		&account.InitiatedAt,
		&account.ConnectedAt,
		&account.DisconnectedAt,
		&account.CreatedAt,
		&account.CreatedBy,
		&account.UpdatedAt,
		&account.DeletedAt,
	); err != nil {
		if pgx.ErrNoRows == err {
			r.logger.Infofctx(provider.AppLog, ctx, "DB query FindByAccountID: account_id=%s not found", id)
			return nil, ErrDeviceNotFound
		}
		r.logger.Errorfctx(provider.AppLog, ctx, false, "DB query FindByAccountID error: account_id=%s, err=%v", id, err)
		err := fmt.Errorf("failed to scan account: %w", err)
		return nil, err
	}

	r.logger.Infofctx(provider.AppLog, ctx, "DB query FindByAccountID success: account_id=%s, sender_jid=%s", account.AccountID, func() string {
		if account.SenderJID != nil {
			return *account.SenderJID
		}
		return ""
	}())
	return &account, nil
}
