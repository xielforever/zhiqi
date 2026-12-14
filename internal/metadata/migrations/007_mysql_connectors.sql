ALTER TABLE zhiqi.connectors DROP CONSTRAINT connectors_kind_check;
ALTER TABLE zhiqi.connectors ADD CONSTRAINT connectors_kind_check
  CHECK (kind IN ('postgresql','redis','jenkins','kubernetes','mysql'));
