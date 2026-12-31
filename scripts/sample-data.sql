-- Sample user and habits for development. Run it after init.sql.
-- Releases do not include it.

/* Populate users */
/* Note: Passwords should be hashed in a real application */
INSERT INTO users (username, password_hash, email) VALUES
('janeDoe101', 'password', 'jane.doe@example.com');

/* Populate habits */
INSERT INTO habits (name, lastDone, streak, frequency, startDate, endDate, description, category_id, user_id, status, reminder_time, priority) VALUES
('Drink Water', '2023-10-01', 5, 'daily', '2023-09-01', NULL, 'Stay hydrated!', 1, 1, 'active', '08:00:00', 1),
('Exercise', '2023-10-02', 10, 'weekly', '2023-09-15', NULL, 'Stay fit and healthy!', 2, 1, 'active', '07:00:00', 2),
('Read a Book', '2023-10-03', 7, 'weekly', '2023-09-20', NULL, 'Expand your knowledge!', 5, 1, 'active', '20:00:00', 3),
('Meditate', '2023-10-01', 3, 'daily', '2023-09-10', NULL, 'Clear your mind!', 4, 1, 'active', '06:00:00', 1),
('Learn a Language', '2023-10-02', 2, 'weekly', '2023-09-25', NULL, 'Expand your horizons!', 5, 1, 'active', '19:00:00', 2);
