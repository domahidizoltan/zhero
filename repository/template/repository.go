// Package template is the repository to manage template configurations.
package template

import (
	"context"
	"database/sql"

	domain "github.com/domahidizoltan/zhero/domain/template"
	"github.com/domahidizoltan/zhero/pkg/database"
)

const (
	getTemplateByIdentifier = `
		SELECT identifier, secondary_identifier, template, meta, enabled
		FROM template
		WHERE identifier = ? AND secondary_identifier = ?
	`

	saveTemplate = `
		INSERT INTO template (identifier, secondary_identifier, template, meta, enabled)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(identifier, secondary_identifier) DO UPDATE SET
			template_content = excluded.template_content,
			meta = excluded.meta,
			enabled = excluded.enabled
	`

	listTemplates = `
		SELECT identifier, secondary_identifier, template, meta, enabled
		FROM template
	`
)

type Repository struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByIdentifier(ctx context.Context, identifier, secondaryIdentifier string) (*domain.TemplateConfig, error) {
	row := r.db.QueryRowContext(ctx, getTemplateByIdentifier, identifier, secondaryIdentifier)

	var config domain.TemplateConfig
	err := row.Scan(
		&config.Identifier,
		&config.SecondaryIdentifier,
		&config.Template,
		&config.Meta,
		&config.Enabled,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &config, nil
}

func (r *Repository) Save(ctx context.Context, config *domain.TemplateConfig) error {
	tx := database.GetTx(ctx)
	if tx == nil {
		return database.ErrTransactionNotFound
	}

	_, err := tx.ExecContext(ctx, saveTemplate,
		config.Identifier,
		config.SecondaryIdentifier,
		config.Template,
		config.Meta,
		config.Enabled,
	)
	return err
}

func (r *Repository) List(ctx context.Context) ([]*domain.TemplateConfig, error) {
	rows, err := r.db.QueryContext(ctx, listTemplates)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var configs []*domain.TemplateConfig
	for rows.Next() {
		var config domain.TemplateConfig
		if err := rows.Scan(
			&config.Identifier,
			&config.SecondaryIdentifier,
			&config.Template,
			&config.Meta,
			&config.Enabled,
		); err != nil {
			return nil, err
		}
		configs = append(configs, &config)
	}
	return configs, rows.Err()
}
