-- Create holidays table
CREATE TABLE IF NOT EXISTS holidays (
    id SERIAL PRIMARY KEY,
    day VARCHAR(50) NOT NULL,
    date VARCHAR(50) NOT NULL,
    year INT NOT NULL,
    occasion VARCHAR(200) NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Insert Belize holidays for 2026
INSERT INTO holidays (day, date, year, occasion) VALUES
('Wednesday', 'January 1', 2026, 'New Year''s Day'),
('Monday', 'March 9', 2026, 'Baron Bliss Day'),
('Friday', 'April 10', 2026, 'Good Friday'),
('Saturday', 'April 11', 2026, 'Holy Saturday'),
('Monday', 'April 13', 2026, 'Easter Monday'),
('Friday', 'May 1', 2026, 'Labour Day'),
('Monday', 'May 25', 2026, 'Commonwealth Day'),
('Thursday', 'September 10', 2026, 'St. George''s Caye Day'),
('Monday', 'September 21', 2026, 'Independence Day'),
('Monday', 'October 12', 2026, 'Pan American Day'),
('Thursday', 'November 19', 2026, 'Garifuna Settlement Day'),
('Friday', 'December 25', 2026, 'Christmas Day'),
('Saturday', 'December 26', 2026, 'Boxing Day');

-- Create indexes
CREATE INDEX idx_year ON holidays(year);
CREATE INDEX idx_date ON holidays(date);