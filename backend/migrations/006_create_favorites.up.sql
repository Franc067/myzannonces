-- 006_create_favorites.up.sql
CREATE TABLE favorites (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    announce_id UUID NOT NULL REFERENCES annonces(id) ON DELETE CASCADE,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    UNIQUE (user_id, announce_id),
    INDEX idx_user_id (user_id),
    INDEX idx_announce_id (announce_id)
);
