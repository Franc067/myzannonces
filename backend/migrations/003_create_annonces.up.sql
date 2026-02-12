-- 003_create_annonces.up.sql
CREATE TABLE annonces (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    title VARCHAR(255) NOT NULL,
    description TEXT NOT NULL,
    category VARCHAR(50) NOT NULL,
    sub_category VARCHAR(50),
    price DECIMAL(10, 2) NOT NULL,
    currency VARCHAR(3) DEFAULT 'CHF',
    status VARCHAR(20) DEFAULT 'active',
    
    -- Localisation
    city VARCHAR(100),
    postal_code VARCHAR(10),
    region VARCHAR(100),
    address VARCHAR(255),
    latitude DECIMAL(10, 8),
    longitude DECIMAL(11, 8),
    
    -- Attributs flexibles
    attributes JSONB DEFAULT '{}',
    
    -- Photos
    photo_urls TEXT[],
    
    -- Métadonnées
    views INTEGER DEFAULT 0,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    expires_at TIMESTAMP DEFAULT (CURRENT_TIMESTAMP + INTERVAL '30 days'),
    deleted_at TIMESTAMP,
    
    INDEX idx_user_id (user_id),
    INDEX idx_category (category),
    INDEX idx_region (region),
    INDEX idx_status (status),
    INDEX idx_price (price),
    INDEX idx_created_at (created_at),
    INDEX idx_expires_at (expires_at)
);

-- Géolocalisation avec PostGIS
ALTER TABLE annonces ADD COLUMN location GEOMETRY(POINT, 4326);

-- Trigger pour mettre à jour le point géométrique
CREATE OR REPLACE FUNCTION update_annonce_location()
RETURNS TRIGGER AS $$
BEGIN
    IF NEW.latitude IS NOT NULL AND NEW.longitude IS NOT NULL THEN
        NEW.location := ST_SetSRID(ST_MakePoint(NEW.longitude, NEW.latitude), 4326);
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER annonces_location_trigger
BEFORE INSERT OR UPDATE ON annonces
FOR EACH ROW
EXECUTE FUNCTION update_annonce_location();

-- Index spatial pour les recherches géospatiales
CREATE INDEX idx_annonces_location ON annonces USING GIST(location);

-- Trigger pour updated_at
CREATE TRIGGER annonces_updated_at_trigger
BEFORE UPDATE ON annonces
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
