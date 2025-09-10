-- Initialize bookstore database
CREATE DATABASE IF NOT EXISTS bookstore;
USE bookstore;

-- Source the table creation scripts
SOURCE 001_create_categories_table.sql;
SOURCE 002_create_books_table.sql;
