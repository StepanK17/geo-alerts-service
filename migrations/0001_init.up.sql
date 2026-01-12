CREATE TABLE IF NOT EXISTS incidents (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    description TEXT,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    radius DOUBLE PRECISION NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'active',
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT incidents_status_check CHECK (status IN ('active', 'inactive')),
    CONSTRAINT incidents_latitude_check CHECK (latitude >= -90 AND latitude <= 90),
    CONSTRAINT incidents_longitude_check CHECK (longitude >= -180 AND longitude <= 180),
    CONSTRAINT incidents_radius_check CHECK (radius > 0)
);

CREATE INDEX IF NOT EXISTS idx_incidents_status ON incidents(status);

CREATE INDEX IF NOT EXISTS idx_incidents_coordinates ON incidents(latitude, longitude) 
    WHERE status = 'active';

CREATE TABLE IF NOT EXISTS location_checks (
    id BIGSERIAL PRIMARY KEY,
    user_id VARCHAR(255) NOT NULL,
    latitude DOUBLE PRECISION NOT NULL,
    longitude DOUBLE PRECISION NOT NULL,
    checked_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT location_checks_latitude_check CHECK (latitude >= -90 AND latitude <= 90),
    CONSTRAINT location_checks_longitude_check CHECK (longitude >= -180 AND longitude <= 180)
);

CREATE INDEX IF NOT EXISTS idx_location_checks_checked_at ON location_checks(checked_at);

CREATE INDEX IF NOT EXISTS idx_location_checks_user_id ON location_checks(user_id);

CREATE TABLE IF NOT EXISTS location_check_incidents (
    id BIGSERIAL PRIMARY KEY,
    location_check_id BIGINT NOT NULL REFERENCES location_checks(id) ON DELETE CASCADE,
    incident_id BIGINT NOT NULL REFERENCES incidents(id) ON DELETE CASCADE,
    distance DOUBLE PRECISION NOT NULL,
    
    CONSTRAINT location_check_incidents_unique UNIQUE (location_check_id, incident_id)
);

CREATE INDEX IF NOT EXISTS idx_location_check_incidents_incident_id 
    ON location_check_incidents(incident_id);

CREATE TABLE IF NOT EXISTS webhook_tasks (
    id BIGSERIAL PRIMARY KEY,
    location_check_id BIGINT NOT NULL REFERENCES location_checks(id) ON DELETE CASCADE,
    user_id VARCHAR(255) NOT NULL,
    payload JSONB NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    last_attempt_at TIMESTAMP WITH TIME ZONE,
    error_message TEXT,
    created_at TIMESTAMP WITH TIME ZONE NOT NULL DEFAULT NOW(),
    
    CONSTRAINT webhook_tasks_status_check CHECK (status IN ('pending', 'sent', 'failed'))
);

CREATE INDEX IF NOT EXISTS idx_webhook_tasks_status ON webhook_tasks(status) 
    WHERE status = 'pending';

CREATE OR REPLACE FUNCTION update_updated_at_column()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = NOW();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER incidents_updated_at
    BEFORE UPDATE ON incidents
    FOR EACH ROW
    EXECUTE FUNCTION update_updated_at_column();
