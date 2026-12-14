REVOKE ALL ON SCHEMA public,zhiqi FROM PUBLIC;
GRANT USAGE ON SCHEMA zhiqi TO zhiqi_app;
GRANT EXECUTE ON FUNCTION zhiqi.lock_auth_epoch(uuid) TO zhiqi_app;
GRANT EXECUTE ON FUNCTION zhiqi.lock_auth_epoch_exclusive(uuid) TO zhiqi_app;
GRANT SELECT ON ALL TABLES IN SCHEMA zhiqi TO zhiqi_app;
GRANT INSERT ON zhiqi.actions,zhiqi.attempts,zhiqi.executions,zhiqi.audit_events TO zhiqi_app;
GRANT UPDATE(state) ON zhiqi.actions,zhiqi.attempts TO zhiqi_app;
GRANT UPDATE(dispatch_state,request_status,result_ciphertext) ON zhiqi.executions TO zhiqi_app;
GRANT USAGE ON ALL SEQUENCES IN SCHEMA zhiqi TO zhiqi_app;
GRANT INSERT ON zhiqi.managed_actions,zhiqi.managed_executions,zhiqi.managed_decisions,zhiqi.managed_audit,zhiqi.control_operations,zhiqi.notification_outbox TO zhiqi_app;
GRANT UPDATE(state,revision,cancel_requested) ON zhiqi.managed_actions TO zhiqi_app;
GRANT UPDATE(request_status,dispatch_state,side_effect_status,result_ciphertext) ON zhiqi.managed_executions TO zhiqi_app;
GRANT UPDATE ON zhiqi.notification_outbox TO zhiqi_app;
GRANT INSERT,UPDATE,DELETE ON zhiqi.control_members,zhiqi.control_resources,zhiqi.tool_grants,zhiqi.reviewer_grants,zhiqi.control_rules TO zhiqi_app;
GRANT UPDATE(revision) ON zhiqi.control_heads TO zhiqi_app;
GRANT UPDATE(enabled,can_read,scope_id) ON zhiqi.principals TO zhiqi_app;
GRANT INSERT,UPDATE,DELETE ON zhiqi.control_groups,zhiqi.group_members,zhiqi.group_tool_grants,zhiqi.group_reviewer_grants TO zhiqi_app;
GRANT EXECUTE ON FUNCTION zhiqi.has_tool_grant(uuid,uuid,text),zhiqi.has_reviewer_grant(uuid,uuid,text) TO zhiqi_app;
GRANT INSERT ON zhiqi.connectors,zhiqi.connector_grants,zhiqi.connector_audit TO zhiqi_app;
GRANT UPDATE(revision,enabled,test_status,tested_at) ON zhiqi.connectors TO zhiqi_app;

GRANT SELECT,INSERT,DELETE ON zhiqi.connector_group_grants TO zhiqi_app;
GRANT DELETE ON zhiqi.connector_grants TO zhiqi_app;
GRANT UPDATE(config_ciphertext,probe_code,archived_at) ON zhiqi.connectors TO zhiqi_app;

GRANT INSERT ON zhiqi.principals TO zhiqi_app;
GRANT UPDATE(display_name,token_hash,expires_at) ON zhiqi.principals TO zhiqi_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON zhiqi.console_logins TO zhiqi_app;
GRANT SELECT,INSERT,UPDATE,DELETE ON zhiqi.notification_channels TO zhiqi_app;
