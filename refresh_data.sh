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
    reps INTEGER NOT NULL
);

-- Insert dummy lift data
INSERT INTO lifts (id, created_at, lift_type, weight, reps) VALUES
('1', datetime('now', '-2 hours'), 'Snatch', 62.5, 1),
('2', datetime('now', '-1 hour'), 'Clean & Jerk', 82.5, 1),
('3', datetime('now', '-30 minutes'), 'Front Squat', 95.0, 3),
('4', datetime('now', '-1 day', '-6 hours'), 'Snatch', 60.0, 1),
('5', datetime('now', '-1 day', '-5 hours'), 'Snatch', 65.0, 1),
('6', datetime('now', '-1 day', '-4 hours'), 'Clean', 75.0, 1),
('7', datetime('now', '-1 day', '-3 hours'), 'Deadlift', 125.0, 5),
('8', datetime('now', '-2 days'), 'Clean & Jerk', 80.0, 1),
('9', datetime('now', '-3 days', '-2 hours'), 'Snatch', 67.5, 1),
('10', datetime('now', '-3 days', '-1 hour'), 'Clean', 77.5, 1),
('11', datetime('now', '-3 days', '-30 minutes'), 'Clean & Jerk', 85.0, 1),
('12', datetime('now', '-4 days'), 'Deadlift', 130.0, 3),
('13', datetime('now', '-5 days', '-3 hours'), 'Snatch', 65.0, 1),
('14', datetime('now', '-5 days', '-1 hour'), 'Front Squat', 85.0, 5),
('15', datetime('now', '-6 days', '-2 hours'), 'Clean', 72.5, 1),
('16', datetime('now', '-7 days'), 'Snatch', 70.0, 1);

EOF

echo "Database refresh complete!"
echo "- Created stance.db with users and lifts tables"
echo "- Added default user credentials: user:pass"
echo "- Inserted 16 dummy lift records"