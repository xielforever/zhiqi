package metadata

import (
	"context"
	"errors"
)

// CheckReady uses the runtime role without writing ledger or identity records.
// Privilege checks cover the normal claim/completion path; LIMIT 0 verifies
// required tables and columns without returning any tenant's stored payload.
func (s *Store) CheckReady(ctx context.Context) error {
	var ready bool
	err := s.Pool.QueryRow(ctx, `SELECT
		coalesce((SELECT max(version) IN (4,5,6,7,8,9,10,11) FROM zhiqi.schema_versions),false)
		AND current_setting('transaction_read_only')='off'
		AND NOT (r.rolsuper OR r.rolcreatedb OR r.rolcreaterole)
		AND NOT has_schema_privilege(current_user,'zhiqi','CREATE')
		AND NOT has_table_privilege(current_user,'zhiqi.audit_events','UPDATE,DELETE,TRUNCATE')
		AND has_function_privilege(current_user,'zhiqi.lock_auth_epoch(uuid)','EXECUTE')
		AND has_function_privilege(current_user,'zhiqi.lock_auth_epoch_exclusive(uuid)','EXECUTE')
		AND has_function_privilege(current_user,'zhiqi.has_tool_grant(uuid,uuid,text)','EXECUTE')
		AND has_function_privilege(current_user,'zhiqi.has_reviewer_grant(uuid,uuid,text)','EXECUTE')
		AND NOT has_table_privilege(current_user,'zhiqi.managed_audit','UPDATE,DELETE,TRUNCATE')
		AND (SELECT bool_and(has_table_privilege(current_user,tbl,priv)) FROM (VALUES
			('zhiqi.authorization_heads','SELECT'),('zhiqi.principals','SELECT'),
			('zhiqi.actions','SELECT'),('zhiqi.actions','INSERT'),
			('zhiqi.attempts','SELECT'),('zhiqi.attempts','INSERT'),
			('zhiqi.executions','SELECT'),('zhiqi.executions','INSERT'),
			('zhiqi.audit_events','SELECT'),('zhiqi.audit_events','INSERT'),
			('zhiqi.managed_actions','SELECT'),('zhiqi.managed_actions','INSERT'),
			('zhiqi.managed_executions','SELECT'),('zhiqi.managed_executions','INSERT'),
			('zhiqi.managed_decisions','SELECT'),('zhiqi.managed_decisions','INSERT'),
			('zhiqi.managed_audit','SELECT'),('zhiqi.managed_audit','INSERT'),
			('zhiqi.control_resources','SELECT'),('zhiqi.control_rules','SELECT'),
			('zhiqi.control_heads','SELECT'),('zhiqi.control_members','SELECT'),
			('zhiqi.tool_grants','SELECT'),('zhiqi.reviewer_grants','SELECT'),
			('zhiqi.control_operations','SELECT'),('zhiqi.control_operations','INSERT'),('zhiqi.notification_outbox','SELECT')
			,('zhiqi.control_groups','SELECT'),('zhiqi.group_members','SELECT'),
			('zhiqi.group_tool_grants','SELECT'),('zhiqi.group_reviewer_grants','SELECT')
		) AS required(tbl,priv))
		AND has_column_privilege(current_user,'zhiqi.actions','state','UPDATE')
		AND has_column_privilege(current_user,'zhiqi.attempts','state','UPDATE')
		AND has_column_privilege(current_user,'zhiqi.executions','dispatch_state','UPDATE')
		AND has_column_privilege(current_user,'zhiqi.executions','request_status','UPDATE')
		AND has_column_privilege(current_user,'zhiqi.executions','result_ciphertext','UPDATE')
		AND has_sequence_privilege(current_user,pg_get_serial_sequence('zhiqi.audit_events','seq'),'USAGE')
		FROM pg_roles r WHERE r.rolname=current_user`).Scan(&ready)
	if err != nil {
		return err
	}
	if !ready {
		return errors.New("metadata schema or runtime privileges are not ready")
	}
	_, err = s.Pool.Exec(ctx, `SELECT p.org_id,p.id,p.enabled,p.token_hash,p.expires_at,p.can_read,p.scope_id,
		h.auth_epoch,a.id,a.plan_hash,a.plan_ciphertext,a.state,t.id,t.state,
		e.id,e.request_status,e.dispatch_state,e.result_ciphertext,v.seq,v.event_type,v.created_at
		FROM zhiqi.principals p,zhiqi.authorization_heads h,zhiqi.actions a,
		zhiqi.attempts t,zhiqi.executions e,zhiqi.audit_events v LIMIT 0`)
	if err != nil {
		return err
	}
	_, err = s.Pool.Exec(ctx, `SELECT a.plan_hash,a.plan_ciphertext,a.config_revision,a.binding_hash,a.cancel_requested,e.hard_deadline,e.side_effect_status,e.result_ciphertext,d.reviewer_id,o.attempts,o.lease_until FROM zhiqi.managed_actions a,zhiqi.managed_executions e,zhiqi.managed_decisions d,zhiqi.notification_outbox o LIMIT 0`)
	return err
}
