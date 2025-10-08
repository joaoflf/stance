#!/bin/bash

echo "Refreshing stance database..."

# Find and remove any existing stance.db files
echo "Removing existing stance.db files..."
find . -name "stance.db" -type f -delete
find . -name "stance.sqlite" -type f -delete
find . -name "stance.sqlite3" -type f -delete

# Create new SQLite database with user credentials
echo "Creating new stance.db database..."
sqlite3 stance.db << 'EOF'
-- Create users table with default credentials
CREATE TABLE users (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    username TEXT UNIQUE NOT NULL,
    password TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

-- Insert default user (user:pass)
INSERT INTO users (username, password) VALUES ('user', 'pass');

-- Create lifts table
CREATE TABLE lifts (
    id TEXT PRIMARY KEY,
    created_at DATETIME NOT NULL,
    lift_type TEXT NOT NULL,
    weight REAL NOT NULL,
    reps INTEGER NOT NULL,
    video_bucket TEXT,
    video_key TEXT
);

-- Insert dummy lift data
INSERT INTO lifts (id, created_at, lift_type, weight, reps, video_bucket, video_key) VALUES
('1', '2025-09-03 08:00:00', 'Clean', 80.0, 1, 'stance', 'lifts/clean.mp4'),
('2', '2025-09-02 08:00:00', 'Snatch', 50.0, 1, 'stance', 'lifts/snatch.mp4');

EOF

echo "Database refresh complete!"
echo "- Created stance.db with users and lifts tables"
echo "- Added default user credentials: user:pass"
echo "- Inserted 2 dummy lift records"