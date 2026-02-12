-- 004_create_ratings.up.sql
CREATE TABLE ratings (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    announce_id UUID REFERENCES annonces(id) ON DELETE CASCADE,
    rated_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    rater_user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    score INTEGER CHECK (score >= 1 AND score <= 5),
    comment TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    
    INDEX idx_announce_id (announce_id),
    INDEX idx_rated_user_id (rated_user_id),
    INDEX idx_rater_user_id (rater_user_id),
    UNIQUE (announce_id, rater_user_id)
);
