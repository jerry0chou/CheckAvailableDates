# Appointment Availability Checker

A Go program that monitors API endpoints for appointment availability and sends email notifications when appointments become available.

## Features

- 🔍 Monitors multiple API endpoints for appointment availability
- 📧 Sends email notifications when appointments are found
- ⏰ Random check intervals (30-60 minutes) to avoid being blocked
- 🛡️ Error handling and retry logic
- 📊 Real-time status updates and logging
- 🐳 Docker support for easy deployment
- 🌍 Configurable timezone support
- 🔗 Support for up to 10 configurable monitoring URLs

## Prerequisites

- Docker and Docker Compose (recommended) OR
- Go 1.24 or higher
- Email account with SMTP access (Gmail, Outlook, etc.)
- App Password (if using Gmail with 2FA)

## Setup

### Option 1: Docker (Recommended)

#### Prerequisites
- Docker and Docker Compose installed

#### Quick Start
1. **Clone and navigate to the directory**
   ```bash
   cd /path/to/CheckAvailableDates
   ```

2. **Set up environment variables**
   ```bash
   # Copy the example environment file
   cp env.example .env
   
   # Edit .env with your credentials and URLs
   nano .env  # or use your preferred editor
   ```

3. **Configure your settings in .env file**
   ```bash
   FROM_EMAIL=your-email@gmail.com
   FROM_PASSWORD=your-app-password
   TO_EMAIL=recipient@gmail.com
   SMTP_HOST=smtp.gmail.com
   SMTP_PORT=587
   TZ=America/Toronto
   
   # Configure URLs to monitor (up to 10 URLs)
   MONITOR_URL_1=https://example.com/api/appointments?param1=value1
   MONITOR_URL_2=https://example.com/api/appointments?param2=value2
   ```

4. **Build and run with Docker Compose**
   ```bash
   # Build and start the container
   docker-compose up -d
   
   # View logs
   docker-compose logs -f
   
   # Stop the container
   docker-compose down
   ```

#### Alternative Docker Commands
```bash
# Build the Docker image manually
docker build -t appointment-checker .

# Run with environment variables
docker run -d \
  --name appointment-checker \
  --restart unless-stopped \
  -e FROM_EMAIL="your-email@gmail.com" \
  -e FROM_PASSWORD="your-app-password" \
  -e TO_EMAIL="recipient@gmail.com" \
  -e TZ="America/Toronto" \
  -e MONITOR_URL_1="https://example.com/api/appointments" \
  -e MONITOR_URL_2="https://example.com/api/appointments" \
  appointment-checker

# View logs
docker logs -f appointment-checker

# Stop and remove
docker stop appointment-checker && docker rm appointment-checker
```

### Option 2: Native Go Installation

#### Prerequisites
- Go 1.24 or higher

#### Setup Steps
1. **Clone and Navigate**
   ```bash
   cd /path/to/CheckAvailableDates
   ```

2. **Set Up Email Configuration**
   You need to set environment variables for email authentication:

   #### For Gmail:
   1. Enable 2-Factor Authentication on your Gmail account
   2. Generate an App Password:
      - Go to Google Account settings
      - Security → 2-Step Verification → App passwords
      - Generate a new app password for "Mail"
   3. Set environment variables:

   ```bash
   export FROM_EMAIL="your-email@gmail.com"
   export FROM_PASSWORD="your-app-password"
   export TO_EMAIL="recipient@gmail.com"
   ```

   #### For other email providers:
   ```bash
   export FROM_EMAIL="your-email@domain.com"
   export FROM_PASSWORD="your-password"
   export TO_EMAIL="recipient@domain.com"
   export SMTP_HOST="smtp.your-provider.com"
   export SMTP_PORT="587"
   ```

3. **Configure URLs to Monitor**
   ```bash
   export MONITOR_URL_1="https://example.com/api/appointments"
   export MONITOR_URL_2="https://example.com/api/appointments"
   ```

4. **Build and Run**
   ```bash
   # Build the program
   go build -o appointment-checker

   # Run the program
   ./appointment-checker
   ```

   Or run directly:
   ```bash
   go run main.go
   ```

## Configuration

### URL Configuration
You can configure custom URLs using environment variables:
- `MONITOR_URL_1` through `MONITOR_URL_10` (up to 10 URLs supported)
- All configured URLs will be monitored for appointment availability

### Email Configuration
- Configure sender email credentials via `FROM_EMAIL` and `FROM_PASSWORD`
- Set recipient email via `TO_EMAIL` environment variable

## Environment Variables

| Variable | Default | Description |
|----------|---------|-------------|
| `FROM_EMAIL` | (required) | Your email address for sending notifications |
| `FROM_PASSWORD` | (required) | Your email password or app password |
| `TO_EMAIL` | (required) | Recipient email address for notifications |
| `SMTP_HOST` | `smtp.gmail.com` | SMTP server hostname |
| `SMTP_PORT` | `587` | SMTP server port |
| `TZ` | `America/Toronto` | Timezone for logging and timestamps |
| `MONITOR_URL_1` | (required) | First URL to monitor for appointments |
| `MONITOR_URL_2` | (optional) | Second URL to monitor for appointments |
| `MONITOR_URL_3` to `MONITOR_URL_10` | (optional) | Additional URLs to monitor |

## How It Works

1. **Monitoring Loop**: The program runs continuously, checking the specified URLs
2. **Random Intervals**: Waits 30-60 minutes (randomly) between checks to avoid rate limiting
3. **API Parsing**: Parses the JSON response and checks if the `appointments` field has any values
4. **Email Notification**: When appointments are found, sends an email with the URLs that have availability
5. **Logging**: Provides real-time status updates in the console

## Sample Output

```
🔍 Starting Appointment Checker...
📅 Monitoring 2 URLs for available appointments...
📧 Will send notifications to: recipient@gmail.com
⏰ Checking every 30-60 minutes randomly
Press Ctrl+C to stop
--------------------------------------------------

🔄 Checking appointments at 2025-10-16 14:30:15
  [1/2] Checking: https://example.com/api/appointments
    ⭕ No appointments available
  [2/2] Checking: https://example.com/api/appointments
    ⭕ No appointments available
📭 No appointments found on any URL
⏳ Next check in 45 minutes (at 15:15:15)
```

## Email Notification Format

When appointments are found, you'll receive an email like this:

```
Subject: 🎉 Appointments Available!

Hi there,

🎉 Great news! 5 appointments are now available across 1 URL(s):

📍 URL: https://example.com/api/appointments
📅 Available appointments (5 slots):

  📆 2025-12-16 (Monday):
    ⏰ 13:30:00 (30 min)

  📆 2025-12-17 (Tuesday):
    ⏰ 15:30:00 (30 min)

  📆 2025-12-18 (Wednesday):
    ⏰ 09:30:00 (30 min)

⚡ Please check the website immediately to book your appointment as slots may fill up quickly!

🕐 Time checked: 2025-10-16 14:30:15

Best regards,
Your Appointment Checker Bot 🤖
```

## Running as a Background Service

### Docker (Recommended):
```bash
# Start in detached mode (runs in background)
docker-compose up -d

# Check status
docker-compose ps

# View logs
docker-compose logs -f

# Stop the service
docker-compose down

# Restart the service
docker-compose restart
```

### Docker Management Commands:
```bash
# Check container status
docker ps

# View real-time logs
docker logs -f appointment-checker

# Execute commands in running container
docker exec -it appointment-checker sh

# Update and restart (after code changes)
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

### Native Installation (macOS/Linux):
```bash
# Run in background
nohup ./appointment-checker > appointment-checker.log 2>&1 &

# Check if running
ps aux | grep appointment-checker

# Stop the process
pkill appointment-checker
```

### Using screen (for native installation):
```bash
# Start a screen session
screen -S appointment-checker

# Run the program
./appointment-checker

# Detach from screen (Ctrl+A, then D)
# Reattach later with: screen -r appointment-checker
```

## Troubleshooting

### Docker Issues
- **Build fails**: Ensure Docker has enough memory allocated (at least 2GB)
- **Container won't start**: Check environment variables in `.env` file
- **Permission denied**: Make sure Docker daemon is running
- **Port conflicts**: The app doesn't expose ports, so this shouldn't be an issue
- **Container stops immediately**: Check logs with `docker-compose logs`

### Email Issues
- **Gmail**: Make sure you're using an App Password, not your regular password
- **Other providers**: Verify SMTP settings and port (usually 587 for TLS)
- **Firewall**: Ensure outbound connections on SMTP port are allowed
- **Docker networking**: Email should work from containers, but check your network policies

### Network Issues
- Check internet connection
- Verify the API URLs are accessible
- Some networks may block outbound SMTP connections
- **Docker**: Container should have internet access by default

### Rate Limiting
- The program uses random intervals to avoid rate limiting
- If you get blocked, increase the minimum interval in the code

### Docker Debugging
```bash
# Check if container is running
docker-compose ps

# View detailed logs
docker-compose logs --tail=100 -f

# Access container shell for debugging
docker exec -it appointment-checker sh

# Check container resource usage
docker stats appointment-checker

# Rebuild from scratch
docker-compose down
docker-compose build --no-cache
docker-compose up -d
```

## API Response Format

The program expects this JSON structure from the API:

```json
{
  "status": 1,
  "data": {
    "appointments": [],
    "closed_days": {
      "2025-10-18": "2025-10-18",
      "2025-10-19": "2025-10-19"
    }
  }
}
```

When appointments are available, the format changes to:

```json
{
  "status": 1,
  "data": {
    "appointments": {
      "1765909800": {
        "timestamp": 1765909800,
        "date": "2025-12-16",
        "time": "13:30:00",
        "slot_id": 309,
        "duration": 30
      }
    },
    "closed_days": {}
  }
}
```

The program checks if the `appointments` field has any elements. If it does, an email notification is sent.

## License

This project is for personal use. Please respect the API's terms of service and rate limits.