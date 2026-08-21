package repository

import (
	"context"
	"fmt"
)

func (p *Postgres) CheckConstraints(ctx context.Context) error {
	checks := []struct{ name, query string }{
		{"schema_migrations", `SELECT 1 FROM schema_migrations LIMIT 1`},
		{"pass_windows", `SELECT 1 FROM pass_windows LIMIT 1`},
		{"conjunction_jobs", `SELECT 1 FROM conjunction_jobs LIMIT 1`},
		{"audit_events", `SELECT 1 FROM audit_events LIMIT 1`},
	}
	for _, check := range checks {
		if _, err := p.pool.Exec(ctx, check.query); err != nil {
			return fmt.Errorf("constraint check %s: %w", check.name, err)
		}
	}
	return nil
}
