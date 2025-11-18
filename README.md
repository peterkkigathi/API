# SubManager API

A comprehensive AI-powered subscription management platform API built with Go. Track, manage, and get in3. **4. **Run the application**uild the application**elligent insights about your personal subscriptions (Netflix, Spotify, etc.) with natural language AI interaction through Google's Gemini API.

## Features

- **Personal Subscription Management**: Track Netflix, Spotify, Disney+, and other recurring subscriptions
- **AI-Powered Chat Interface**: Natural language interaction with Google Gemini for subscription management
- **Smart Analytics Dashboard**: Cost tracking, billing alerts, and spending insights
- **Subscription Intelligence**: AI recommendations for optimizing your subscriptions
- **Multi-Platform Support**: Web dashboard and API for mobile/desktop integration
- **Billing Cycle Tracking**: Monitor upcoming bills and renewal dates
- **Cost Analysis**: Monthly/yearly spending breakdowns and trends
- **User Authentication**: JWT-based secure authentication system
- **Payment Integration**: Stripe integration for premium features
- **Real-time Notifications**: Twilio SMS alerts for important subscription events
- **CORS Support**: Full cross-origin support for web applications

## Tech Stack

- **Backend**: Go 1.23.4 with Gin framework
- **AI Engine**: Google Gemini API for natural language processing
- **Database**: MySQL with optimized subscription queries
- **Authentication**: JWT with secure cookie handling
- **Payments**: Stripe integration for premium features
- **Notifications**: Twilio SMS for billing alerts
- **Caching**: Redis for session management
- **Deployment**: Docker containerization
- **Hosting**: Multi-domain support (submanager.com, newsloop.xyz)

## Project Structure

```
├── api/                    # REST API route handlers
│   ├── personal_subscriptions.go  # Core subscription CRUD operations
│   ├── dashboard.go       # Analytics and insights endpoints
│   ├── conversations.go   # AI chat conversation management
│   ├── users.go           # User authentication and profiles
│   ├── stripe.go          # Payment and billing integration
│   └── subscriptions.go   # Platform subscription features
├── gemini/                # Google Gemini AI service integration
│   ├── subscription_gemini.go     # AI chat for subscription management
│   └── gemini.go          # Core AI service functionality
├── services/              # Business logic layer
│   └── subscription_service.go    # Subscription business logic
├── models/                # Data structures and types
│   └── subscription.go    # Subscription data models
├── db/                    # Database layer
│   ├── db.go              # Database connection and base queries
│   └── subscription_db.go # Subscription-specific database operations
├── middleware/            # HTTP middleware (auth, CORS, logging)
├── stripe/                # Stripe payment processing
├── twilio/                # SMS notification service
├── users/                 # User management and authentication
├── utils/                 # Shared utility functions
├── logging/               # Structured application logging
└── migrations/            # Database schema migrations
```

## Prerequisites

- Go 1.23.4 or later
- MySQL 8.0 or later  
- Google Cloud Platform account with Gemini API access
- Stripe account (for premium features and billing)
- Twilio account (for SMS notifications)
- Redis (optional, for session caching)

## Environment Variables

Create a `.env` file in the root directory with the following variables:

```env
# Database Configuration
DB_HOST=localhost
DB_PORT=3306
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=submanager

# JWT Configuration
JWT_SECRET=your_jwt_secret_key

# Google Gemini API
GEMINI_API_KEY=your_gemini_api_key

# Stripe Configuration
STRIPE_SECRET_KEY=your_stripe_secret_key
STRIPE_WEBHOOK_SECRET=your_stripe_webhook_secret

# Twilio Configuration
TWILIO_ACCOUNT_SID=your_twilio_sid
TWILIO_AUTH_TOKEN=your_twilio_token
TWILIO_PHONE_NUMBER=your_twilio_phone

# Redis Configuration (optional)
REDIS_URL=redis://localhost:6379

# Server Configuration
PORT=8080
GIN_MODE=release
```

## Installation & Setup

1. **Clone the repository**
   ```bash
   git clone https://github.com/CLOD1-cloudweave/api.git
   cd api
   ```

2. **Install dependencies**
   ```bash
   go mod download
   ```

3. **Configure environment variables**
   ```bash
   cp env_template.txt .env
   # Edit .env with your actual configuration values
   ```

5. **Build the application**
   ```bash
   go build -o submanager-api .
   ```

6. **Run the application**
   ```bash
   ./submanager-api
   ```
   
   The API will start on port 9090 by default.

## Docker Setup

### Using Pre-built Image from GitHub Container Registry

1. **Pull and run the latest image**
   ```bash
   docker run -p 9090:9090 --env-file .env ghcr.io/clod1-cloudweave/api:latest
   ```

2. **Pull a specific version**
   ```bash
   docker pull ghcr.io/clod1-cloudweave/api:main
   docker run -p 9090:9090 --env-file .env ghcr.io/clod1-cloudweave/api:main
   ```

### Building Locally

1. **Build the Docker image**
   ```bash
   docker build -t submanager-api .
   ```

2. **Run the locally built image**
   ```bash
   docker run -p 9090:9090 --env-file .env submanager-api
   ```

### Available Image Tags

- `latest` - Latest stable release from main branch
- `main` - Latest development build from main branch  
- `v1.x.x` - Specific semantic version releases
- `main-<sha>` - Specific commit builds

### Docker Compose (recommended)
   ```bash
   docker-compose up -d
   ```

## API Endpoints

### Authentication
- `POST /v1/signuporlogin` - User registration/login with auto-detection

### Personal Subscriptions (Core Features)
- `GET /v1/personal-subscriptions` - Get all user's subscriptions
- `POST /v1/personal-subscriptions` - Add new subscription (Netflix, Spotify, etc.)
- `GET /v1/personal-subscriptions/:id` - Get specific subscription details
- `PUT /v1/personal-subscriptions/:id` - Update subscription information
- `DELETE /v1/personal-subscriptions/:id` - Delete/cancel subscription tracking
- `GET /v1/personal-subscriptions/stats` - Get spending analytics and insights

### AI Chat Interface
- `POST /v1/gemini/chat` - Natural language subscription management
  - "Add my Netflix subscription for $15.99 monthly"
  - "Show me all my active subscriptions"
  - "What's my total monthly spending?"
  - "Cancel my Disney+ subscription"

### Dashboard Analytics  
- `GET /v1/dashboard/stats` - Overview statistics and spending trends
- `GET /v1/dashboard/activity` - Recent subscription activities

### Platform Subscriptions (Premium Features)
- `GET /v1/subscriptions` - Get platform subscription tiers
- `POST /v1/subscriptions` - Subscribe to premium features

### Payment Integration
- `POST /v1/stripe/webhook` - Stripe webhook for payment processing

## GitHub Actions CI/CD Pipeline

### What the GitHub Actions Workflow Does

The `.github/workflows/docker-build-push.yml` file creates an automated CI/CD pipeline that:

1. **Triggers**: Runs automatically on:
   - Push to `main` or `develop` branches
   - Pull requests to `main` branch  
   - Published releases

2. **Build Process**: 
   - Checks out the source code
   - Sets up Docker Buildx for multi-platform builds
   - Authenticates with GitHub Container Registry (GHCR)
   - Extracts metadata for proper image tagging

3. **Docker Build**: 
   - Builds Docker images for both `linux/amd64` and `linux/arm64` platforms
   - Uses GitHub Actions cache to speed up builds
   - Applies security optimizations and build attestations

4. **Image Publishing**:
   - Pushes built images to `ghcr.io/clod1-cloudweave/api`
   - Tags images based on branch, PR, or release version
   - Generates build provenance for supply chain security

### Setting Up Environment Variables for Production

To run the API with proper configuration, you need to set up several services and get API keys:

#### 1. Database Setup (MySQL)
```bash
# Create MySQL database
mysql -u root -p
CREATE DATABASE submanager;
CREATE USER 'submanager_user'@'localhost' IDENTIFIED BY 'your_secure_password';
GRANT ALL PRIVILEGES ON submanager.* TO 'submanager_user'@'localhost';
FLUSH PRIVILEGES;
```

#### 2. Google Gemini API Key
1. Go to [Google AI Studio](https://aistudio.google.com/app/apikey)
2. Create a new API key
3. Add it to your `.env` as `GEMINI_API_KEY=your_key_here`

#### 3. Stripe Configuration (for payments)
1. Create account at [Stripe](https://stripe.com)
2. Get your secret key from Dashboard → Developers → API keys
3. Set up webhooks and get webhook secret
4. Add to `.env`:
   ```
   STRIPE_SECRET_KEY=sk_test_...
   STRIPE_WEBHOOK_SECRET=whsec_...
   ```

#### 4. Twilio Setup (for SMS notifications)
1. Create account at [Twilio](https://twilio.com)
2. Get Account SID and Auth Token from Console
3. Purchase a phone number for SMS
4. Add to `.env`:
   ```
   TWILIO_ACCOUNT_SID=ACxxxxx
   TWILIO_AUTH_TOKEN=xxxxx
   TWILIO_PHONE_NUMBER=+1234567890
   ```

#### 5. JWT Secret
Generate a secure random string for JWT signing:
```bash
openssl rand -base64 32
```
Add to `.env` as `JWT_SECRET=your_generated_secret`

#### 6. Running with Docker (Recommended)
```bash
# Pull latest image from GHCR
docker pull ghcr.io/clod1-cloudweave/api:latest

# Run with environment file
docker run -p 9090:9090 --env-file .env ghcr.io/clod1-cloudweave/api:latest
```

#### 7. Production Docker Compose
Create a `docker-compose.prod.yml`:
```yaml
version: '3.8'
services:
  api:
    image: ghcr.io/clod1-cloudweave/api:latest
    ports:
      - "9090:9090"
    env_file:
      - .env
    restart: unless-stopped
    depends_on:
      - mysql
      - redis

  mysql:
    image: mysql:8.0
    environment:
      MYSQL_ROOT_PASSWORD: ${DB_ROOT_PASSWORD}
      MYSQL_DATABASE: ${DB_NAME}
      MYSQL_USER: ${DB_USER}
      MYSQL_PASSWORD: ${DB_PASSWORD}
    volumes:
      - mysql_data:/var/lib/mysql
    restart: unless-stopped

  redis:
    image: redis:alpine
    restart: unless-stopped

volumes:
  mysql_data:
```

## Testing

Run the test suite:

```bash
# Run all tests
go test ./...

# Run tests with coverage
go test -cover ./...

# Run specific package tests
go test ./api
go test ./services
```

## Database

The application connects to a pre-configured MySQL database with the necessary tables for:
- Personal subscription tracking
- User authentication and management  
- Payment and billing records
- AI conversation history
- Analytics and reporting data

Database schema is already established in the production environment.

## Logging

The application uses structured logging for monitoring subscription operations:
- **INFO**: Subscription operations, user activities
- **ERROR**: Failed operations, AI processing errors  
- **DEBUG**: Detailed AI chat interactions

Logs are written to:
- `contextalarm.log` - Application and subscription operation logs
- `server.log` - HTTP request/response logs
- `newsx.log` - Legacy logging (can be ignored)

## CI/CD Pipeline

The project uses GitHub Actions for automated building and deployment:

### Automated Builds
- **Triggers**: Push to `main`, `develop` branches, Pull Requests, and Releases
- **Multi-platform**: Builds for `linux/amd64` and `linux/arm64`
- **Registry**: Automatically pushes to GitHub Container Registry (GHCR)

### Image Tags
Images are automatically tagged based on events:
- `latest` - Latest build from main branch
- `main` - Latest development build
- `v1.x.x` - Semantic version releases
- `main-<sha>` - Specific commit builds
- `pr-<number>` - Pull request builds

### Security Features
- Build provenance attestation for supply chain security
- GitHub Actions cache optimization for faster builds
- Secure token-based authentication with GHCR

### Accessing Container Images
```bash
# Latest stable release
docker pull ghcr.io/clod1-cloudweave/api:latest

# Development build
docker pull ghcr.io/clod1-cloudweave/api:main

# Specific version
docker pull ghcr.io/clod1-cloudweave/api:v1.0.0
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add some amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.

## Support

For support and questions, please open an issue on the GitHub repository.

## AI Chat Examples

SubManager's AI can understand natural language requests for subscription management:

### Adding Subscriptions
```
User: "I just signed up for Netflix Premium at $19.99 per month"
AI: "Great! I've added Netflix Premium to your subscriptions for $19.99/month. Your next billing date is set for next month."

User: "Add Spotify Family plan, it's $16.99 monthly from Spotify"
AI: "Perfect! Added Spotify Family plan ($16.99/month) to your subscription list."
```

### Managing Existing Subscriptions
```
User: "Show me all my subscriptions"
AI: "Here are your active subscriptions:
- Netflix Premium: $19.99/month (next bill: Dec 15)
- Spotify Family: $16.99/month (next bill: Dec 8)
- Disney+ Bundle: $13.99/month (next bill: Dec 20)
Total monthly cost: $50.97"

User: "Cancel my Disney+ subscription"
AI: "I've removed Disney+ Bundle from your tracked subscriptions. You're now saving $13.99/month!"
```

### Analytics and Insights
```
User: "What's my total monthly spending?"
AI: "Your total monthly subscription spending is $50.97. You have 3 active subscriptions, with your next bill being Spotify on December 8th."

User: "Which subscriptions are most expensive?"
AI: "Here's your spending breakdown:
1. Netflix Premium: $19.99/month (39.7%)
2. Spotify Family: $16.99/month (33.3%) 
3. Disney+ Bundle: $13.99/month (27.0%)"
```

## Changelog

### Latest Updates
- **AI-Powered Subscription Management**: Natural language interface for managing subscriptions
- **Personal Subscription Tracking**: Track Netflix, Spotify, Disney+, and other services
- **Smart Analytics**: Cost analysis, billing alerts, and spending insights  
- **Gemini AI Integration**: Conversational AI for subscription operations
- **Multi-Domain Support**: Production deployment across submanager.com and newsloop.xyz
- **Stripe Integration**: Premium features and billing management
- **Real-time Notifications**: SMS alerts via Twilio integration