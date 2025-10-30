-- Drop indexes
DROP INDEX IF EXISTS idx_vehicles_result_id;
DROP INDEX IF EXISTS idx_films_result_id;
DROP INDEX IF EXISTS idx_search_results_character_name;

-- Drop tables in reverse order (to respect foreign key constraints)
DROP TABLE IF EXISTS vehicles;
DROP TABLE IF EXISTS films;
DROP TABLE IF EXISTS search_results;

