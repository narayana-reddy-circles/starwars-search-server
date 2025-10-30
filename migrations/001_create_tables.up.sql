-- Create search_results table
CREATE TABLE IF NOT EXISTS search_results (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    character_name TEXT NOT NULL,
    searched_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
    created_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- Create films table
CREATE TABLE IF NOT EXISTS films (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    result_id INTEGER NOT NULL,
    title TEXT NOT NULL,
    episode_id INTEGER NOT NULL,
    release_date TEXT NOT NULL,
    FOREIGN KEY (result_id) REFERENCES search_results(id) ON DELETE CASCADE
);

-- Create vehicles table
CREATE TABLE IF NOT EXISTS vehicles (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    result_id INTEGER NOT NULL,
    name TEXT NOT NULL,
    model TEXT NOT NULL,
    manufacturer TEXT NOT NULL,
    FOREIGN KEY (result_id) REFERENCES search_results(id) ON DELETE CASCADE
);

-- Create indexes for better query performance
CREATE INDEX IF NOT EXISTS idx_search_results_character_name ON search_results(character_name);
CREATE INDEX IF NOT EXISTS idx_films_result_id ON films(result_id);
CREATE INDEX IF NOT EXISTS idx_vehicles_result_id ON vehicles(result_id);

