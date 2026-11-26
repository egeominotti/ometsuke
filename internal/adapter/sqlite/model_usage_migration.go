package sqlite

import (
	"context"
	"database/sql"
	"errors"
)

// Three preview releases recorded v13. The most recent already has durable
// attempts. Select the additive migration within the same version transaction.
func upgradeModelCalls(ctx context.Context, tx *sql.Tx, lifecycleSQL string) error {
	var hasCost, hasKey, hasDuration bool
	err := tx.QueryRowContext(ctx, `SELECT max(name='cost_complete'), max(name='call_key'), max(name='duration_known')
		FROM pragma_table_info('model_calls')`).Scan(&hasCost, &hasKey, &hasDuration)
	if err != nil {
		return err
	}
	if hasKey != hasDuration {
		return errors.New("unsupported partial model-call lifecycle schema")
	}
	if !hasCost {
		// Rates for historical missing counts were not recorded. Only both
		// observed directions without an unaccounted retry prove completeness.
		_, err = tx.ExecContext(ctx, `ALTER TABLE model_calls ADD COLUMN cost_complete INTEGER NOT NULL DEFAULT 0;
			UPDATE model_calls SET cost_complete=1 WHERE http_attempts<=1
			AND input_source IN ('reported','estimated') AND output_source IN ('reported','estimated')`)
		if err != nil {
			return err
		}
	}
	if !hasKey {
		_, err = tx.ExecContext(ctx, lifecycleSQL)
	}
	return err
}
