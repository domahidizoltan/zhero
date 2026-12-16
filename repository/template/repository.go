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
		SELECT schema_name, identifier, template, meta, enabled
		FROM template
		WHERE schema_name = ? AND identifier = ?
	`

	saveTemplate = `
		INSERT INTO template (schema_name, identifier, template, meta, enabled)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(schema_name, identifier) DO UPDATE SET
			template = excluded.template,
			meta = excluded.meta,
			enabled = excluded.enabled
	`

	listTemplates = `
		SELECT schema_name, identifier, template, meta, enabled
		FROM template
	`
)

type Repository struct {
	db *sql.DB
}

func NewRepo(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) GetByIdentifier(ctx context.Context, schemaName, identifier string) (*domain.TemplateConfig, error) {
	row := r.db.QueryRowContext(ctx, getTemplateByIdentifier, schemaName, identifier)

	var config domain.TemplateConfig
	err := row.Scan(
		&config.SchemaName,
		&config.Identifier,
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
		config.SchemaName,
		config.Identifier,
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
			&config.SchemaName,
			&config.Identifier,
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
