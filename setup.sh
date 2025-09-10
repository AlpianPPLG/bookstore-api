#!/bin/bash

echo "Setting up Bookstore API..."

# Check if Go is installed
if ! command -v go &> /dev/null; then
    echo "Error: Go is not installed. Please install Go 1.21 or higher."
    exit 1
fi

# Check if MySQL is installed
if ! command -v mysql &> /dev/null; then
    echo "Error: MySQL is not installed. Please install MySQL 5.7 or higher."
    exit 1
fi

echo "Installing Go dependencies..."
go mod tidy

echo "Creating .env file from template..."
if [ ! -f .env ]; then
    cp env.example .env
    echo "Please update the .env file with your database credentials."
else
    echo ".env file already exists."
fi

echo "Setting up database..."
echo "Please run the following command to set up your database:"
echo "mysql -u root -p < scripts/init_database.sql"

echo "Setup complete! Run 'go run main.go' to start the server."
