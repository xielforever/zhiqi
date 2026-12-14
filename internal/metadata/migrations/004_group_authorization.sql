CREATE TABLE zhiqi.control_groups (
 org_id uuid NOT NULL REFERENCES zhiqi.control_heads, id uuid NOT NULL,
 name text NOT NULL CHECK(length(name) BETWEEN 1 AND 100), enabled boolean NOT NULL DEFAULT false,
 PRIMARY KEY(org_id,id), UNIQUE(org_id,name)
);
CREATE TABLE zhiqi.group_members (
 org_id uuid NOT NULL, group_id uuid NOT NULL, principal_id uuid NOT NULL,
 PRIMARY KEY(org_id,group_id,principal_id),
 FOREIGN KEY(org_id,group_id) REFERENCES zhiqi.control_groups(org_id,id),
 FOREIGN KEY(org_id,principal_id) REFERENCES zhiqi.principals(org_id,id)
);
CREATE TABLE zhiqi.group_tool_grants (
 org_id uuid NOT NULL, group_id uuid NOT NULL, tool_name text NOT NULL, allowed boolean NOT NULL DEFAULT false,
 PRIMARY KEY(org_id,group_id,tool_name), FOREIGN KEY(org_id,group_id) REFERENCES zhiqi.control_groups(org_id,id)
);
CREATE TABLE zhiqi.group_reviewer_grants (
 org_id uuid NOT NULL, group_id uuid NOT NULL, resource_name text NOT NULL, allowed boolean NOT NULL DEFAULT false,
 PRIMARY KEY(org_id,group_id,resource_name), FOREIGN KEY(org_id,group_id) REFERENCES zhiqi.control_groups(org_id,id),
 FOREIGN KEY(org_id,resource_name) REFERENCES zhiqi.control_resources(org_id,name)
);
CREATE TRIGGER control_groups_revision BEFORE INSERT OR UPDATE OR DELETE ON zhiqi.control_groups FOR EACH ROW EXECUTE FUNCTION zhiqi.bump_control_revision();
CREATE TRIGGER group_members_revision BEFORE INSERT OR UPDATE OR DELETE ON zhiqi.group_members FOR EACH ROW EXECUTE FUNCTION zhiqi.bump_control_revision();
CREATE TRIGGER group_tool_grants_revision BEFORE INSERT OR UPDATE OR DELETE ON zhiqi.group_tool_grants FOR EACH ROW EXECUTE FUNCTION zhiqi.bump_control_revision();
CREATE TRIGGER group_reviewer_grants_revision BEFORE INSERT OR UPDATE OR DELETE ON zhiqi.group_reviewer_grants FOR EACH ROW EXECUTE FUNCTION zhiqi.bump_control_revision();
-- One authorization function is used by list, request, approval and resume.
-- An explicit principal false overrides grants inherited from groups.
CREATE FUNCTION zhiqi.has_tool_grant(target_org uuid,target_principal uuid,target_tool text) RETURNS boolean
LANGUAGE sql STABLE SET search_path=pg_catalog AS $$
 SELECT coalesce((SELECT allowed FROM zhiqi.tool_grants WHERE org_id=target_org AND principal_id=target_principal AND tool_name=target_tool),
  EXISTS(SELECT 1 FROM zhiqi.group_tool_grants g JOIN zhiqi.control_groups c ON (c.org_id,c.id)=(g.org_id,g.group_id)
  JOIN zhiqi.group_members m ON (m.org_id,m.group_id)=(g.org_id,g.group_id)
  WHERE g.org_id=target_org AND m.principal_id=target_principal AND g.tool_name=target_tool AND g.allowed AND c.enabled))
$$;
CREATE FUNCTION zhiqi.has_reviewer_grant(target_org uuid,target_principal uuid,target_resource text) RETURNS boolean
LANGUAGE sql STABLE SET search_path=pg_catalog AS $$
 SELECT coalesce((SELECT allowed FROM zhiqi.reviewer_grants WHERE org_id=target_org AND principal_id=target_principal AND resource_name=target_resource),
  EXISTS(SELECT 1 FROM zhiqi.group_reviewer_grants g JOIN zhiqi.control_groups c ON (c.org_id,c.id)=(g.org_id,g.group_id)
  JOIN zhiqi.group_members m ON (m.org_id,m.group_id)=(g.org_id,g.group_id)
  WHERE g.org_id=target_org AND m.principal_id=target_principal AND g.resource_name=target_resource AND g.allowed AND c.enabled))
$$;
REVOKE ALL ON ALL FUNCTIONS IN SCHEMA zhiqi FROM PUBLIC;
REVOKE ALL ON ALL TABLES IN SCHEMA zhiqi FROM PUBLIC;
