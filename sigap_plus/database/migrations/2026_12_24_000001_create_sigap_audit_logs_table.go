package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createSigapAuditLogsTable(ctx context.Context) error {
	return schema.Create(ctx, "sigap_audit_logs", func(table *schema.Blueprint) {
		table.ID()
		table.BigInteger("user_id").Nullable()
		table.String("user_name")
		table.String("module")
		table.String("action")
		table.Text("detail").Nullable()
		table.String("ip_address").Nullable()
		table.Timestamp("created_at").UseCurrent()

		table.Index("module", "created_at")
	})
}
