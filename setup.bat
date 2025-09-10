@echo off
echo Setting up Bookstore API...

REM Check if Go is installed
go version >nul 2>&1
if %errorlevel% neq 0 (
    echo Error: Go is not installed. Please install Go 1.21 or higher.
    exit /b 1
)

REM Check if MySQL is installed
mysql --version >nul 2>&1
if %errorlevel% neq 0 (
    echo Error: MySQL is not installed. Please install MySQL 5.7 or higher.
    exit /b 1
)

echo Installing Go dependencies...
go mod tidy

echo Creating .env file from template...
if not exist .env (
    copy env.example .env
    echo Please update the .env file with your database credentials.
) else (
    echo .env file already exists.
)

echo Setting up database...
echo Please run the following command to set up your database:
echo mysql -u root -p ^< scripts/init_database.sql

echo Setup complete! Run 'go run main.go' to start the server.
pause
