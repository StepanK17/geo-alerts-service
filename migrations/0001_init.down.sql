DROP TRIGGER IF EXISTS incidents_updated_at ON incidents;
DROP FUNCTION IF EXISTS update_updated_at_column();

DROP TABLE IF EXISTS webhook_tasks;
DROP TABLE IF EXISTS location_check_incidents;
DROP TABLE IF EXISTS location_checks;
DROP TABLE IF EXISTS incidents;
