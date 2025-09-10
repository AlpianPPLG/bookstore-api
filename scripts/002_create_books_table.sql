-- Create books table
CREATE TABLE IF NOT EXISTS books (
    id INT AUTO_INCREMENT PRIMARY KEY,
    title VARCHAR(255) NOT NULL,
    author VARCHAR(255) NOT NULL,
    price DECIMAL(10,2) NOT NULL,
    stock INT NOT NULL,
    category_id INT NOT NULL,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    FOREIGN KEY (category_id) REFERENCES categories(id) ON DELETE CASCADE
);

-- Insert sample books
INSERT INTO books (title, author, price, stock, category_id) VALUES 
('The Great Gatsby', 'F. Scott Fitzgerald', 150000.00, 20, 1),
('To Kill a Mockingbird', 'Harper Lee', 180000.00, 15, 1),
('Sapiens', 'Yuval Noah Harari', 200000.00, 25, 2),
('Clean Code', 'Robert C. Martin', 250000.00, 30, 3),
('The Art of War', 'Sun Tzu', 120000.00, 18, 4);
