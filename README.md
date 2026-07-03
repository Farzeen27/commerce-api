**Note:** The application architecture, implementation, and source code in this repository were developed by me. The README was drafted with the assistance of AI to improve clarity and documentation quality, and I have reviewed and verified its accuracy.

# Commerce API

A highly performant, secure, and production-ready E-commerce REST API built in Go (Golang) using the **Gin Web Framework** and **PostgreSQL**. The codebase is designed with Clean Architecture principles, ensuring scalability, maintainability, and clean separation of concerns.

## 🚀 Key Features

*   **Clean Architecture:** Clear separation into HTTP handlers (Controllers), Business Logic (Services), and Database operations (Repositories).
*   **Secure Authentication:** Token-based authentication using Custom JWT tokens and Firebase Auth integration.
*   **Third-party Integrations:**
    *   **Cloudinary:** For secure media uploads and deletion.
    *   **Razorpay:** Integrated payment processing and automated refund mechanism.
    *   **Telegram Bots:** Configured webhook alerts for system events (e.g., low stock alerts).
*   **High Performance DB Access:** Native PostgreSQL integration using `github.com/jackc/pgx/v5` featuring simple protocol query execution mode for optimal query performance.
*   **System Resiliency:** Built-in panic recovery middleware on database repositories and controller execution layers.

---

## 🛠️ Technology Stack

*   **Language:** Go (Golang)
*   **Framework:** Gin Gonic
*   **Database:** YugabyteDB (PostgreSQL) (using `pgx` connection pool)
*   **Authentication:** JWT, Firebase Admin SDK
*   **Services:** Cloudinary API, Razorpay API, Telegram Bot Webhooks

---

## 📦 Directory Structure

```text
├── common/             # Shared utilities (DB connection, Auth, Panic recovery)
├── config/             # Config structures & templates
├── controllers/        # HTTP Handlers (Gin request / response binding)
├── domain/             # Request & Response payloads (DTOs)
├── middleware/         # Gin middleware (JWT authentication)
├── repository/         # Data layer (Direct pgx query execution)
├── router/             # REST route registrations
├── scheduler/          # Cron jobs (Low stock Telegram alert notifications)
├── services/           # Core business logic
├── main.go             # Application entrypoint
├── Procfile            # Deployment script command configurations
├── .gitignore          # Repository ignore definitions
└── .env.example        # Local environment variables template
```

---

## ⚙️ Getting Started

### Prerequisites
*   Go (v1.20+)
*   PostgreSQL

### 1. Database Setup
Initialize your database schema by running the SQL script located in:
```bash
common/script.sql
```

### 2. Environment Configurations
Copy the environment variables template and configure your local credentials:
```bash
cp .env.example .env
```
Fill in the values in your `.env` file (e.g., PostgreSQL credentials, Cloudinary, Razorpay, and Telegram API keys).

### 3. Run the Application
Start the API server locally:
```bash
go run main.go
```
The server will start listening on port `:8080` (or the port defined in your environment).

---

## 🔒 Architectural & Security Decisions

### 1. Insecure Direct Object Reference (IDOR) Mitigation
All user-specific resource operations (such as Cart updates, Wishlists, and Order management) ignore user IDs submitted in the payload and bind operations strictly to the `userId` claim extracted directly from the verified JWT context. This prevents resource manipulation and unauthorized parameter tampering.

### 2. Database Connection Pool & Query Lifecycle (`context.Background()`)
To ensure high system stability under heavy load, the codebase separates connection acquisition timeouts from query execution:
*   **Connection Acquisition:** Acquiring connections from the pool is bound to a request-scoped timeout context (e.g., 20 seconds) to handle queuing bottlenecks during concurrency spikes.
*   **Query Execution:** Database query executions deliberately run using `context.Background()`. Under extreme traffic loads, connection pool contention can delay acquisition, leaving very little time for the query execution if the same context is shared. Decoupling the query context prevents premature cancellations and aborted transactions, with query safety offloaded to database-level indexing and database-side timeouts and query limits.
