-- 007_create_saved_searches.up.sql
CREATE TABLE saved_searches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name VARCHAR(255) NOT NULL,
    query JSONB NOT NULL DEFAULT '{}',
    notify_new BOOLEAN DEFAULT false,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_user_id (user_id)
);

CREATE TRIGGER saved_searches_updated_at_trigger
BEFORE UPDATE ON saved_searches
FOR EACH ROW
EXECUTE FUNCTION update_updated_at_column();
