# TaxiHub - A Go-based Microservices Application

![CI](https://github.com/sefabzn/taxihub/actions/workflows/ci.yml/badge.svg)

TaxiHub is a backend application designed to simulate a taxi-calling service. It consists of two main microservices: an API Gateway and a Driver Service, all containerized with Docker. The application is built with Go, using the Echo web framework and MongoDB for data storage.

## Architecture

```mermaid
graph TD
    subgraph "User"
        direction LR
        User_Client[Client]
    end

    subgraph "API Gateway (localhost:4040)"
        direction LR
        Gateway[gateway]
    end

    subgraph "Backend Services"
        direction LR
        DriverService[driver-service]
        MongoDB[(mongodb)]
    end

    subgraph "API Documentation"
        direction LR
        SwaggerUI[swagger-ui]
    end

    User_Client -- "HTTP Request" --> Gateway
    Gateway -- "Routes to" --> DriverService
    DriverService -- "Reads/Writes" --> MongoDB
    User_Client -- "Views Docs" --> SwaggerUI
```

The application follows a microservices architecture:

*   **API Gateway (`gateway`):** The single entry point for all incoming HTTP requests. It is responsible for:
    *   Routing requests to the appropriate backend service.
    *   JWT-based authentication and authorization.
    *   Rate limiting to prevent abuse.
    *   Request logging.
*   **Driver Service (`driver-service`):** A standalone service that manages driver data and location. It handles the core business logic, including:
    *   Registering new drivers.
    *   Updating driver information.
    *   Listing all drivers.
    *   Finding nearby taxis based on a given location.
*   **MongoDB (`mongodb`):** A NoSQL database used by the Driver Service to store driver information.
*   **Swagger UI (`swagger-ui`):** Provides interactive API documentation, generated from an OpenAPI specification file.

The services are orchestrated using `docker-compose`, allowing the entire application to be started with a single command.

## Features

*   **RESTful API:** A well-defined API for managing drivers and their locations.
*   **JWT Authentication:** Secure your endpoints with JSON Web Tokens.
*   **Rate Limiting:** Protect your API from brute-force attacks.
*   **Scalable Architecture:** The microservices design allows for independent scaling of each component.
*   **Containerized:** The entire application is containerized using Docker, making it easy to deploy and run in any environment.
*   **API Documentation:** Interactive API documentation is available through Swagger UI.
*   **Clean Architecture:** Usage of Data Transfer Objects (DTOs) to decouple API from Domain.
*   **Input Validation:** Robust input validation on DTOs using `go-playground/validator`.
*   **Structured Logging:** Uses `log/slog` for consistent JSON-formatted application logs.
*   **Graceful Shutdown:** Ensures clean termination of the application by handling `SIGTERM` signal, completing active requests, and closing database connections.

## API Endpoints

The following endpoints are available:

*   `POST /auth/token`: Generates a JWT token for authentication.
*   `POST /drivers`: Registers a new driver.
*   `GET /drivers`: Lists all registered drivers (paginated).
*   `PUT /drivers/{id}`: Updates a driver's information.
*   `GET /drivers/nearby`: Finds nearby taxis within a 6km radius, sorted by distance.


## Getting Started

### Prerequisites

*   [Docker](https://www.docker.com/get-started)
*   [Docker Compose](https://docs.docker.com/compose/install/)

### Running the Application

1.  Clone the repository:
    ```bash
    git clone https://github.com/sefabzn/taxihub.git
    cd taxihub
    ```
2.  Start the application using Docker Compose:
    ```bash
    docker-compose up
    ```
    This will build the Docker images and start all the services.

3.  Access the services:
    *   **API Gateway:** `http://localhost:4040`
    *   **Swagger UI:** `http://localhost:4042`

## Running Tests

To run the unit and integration tests, you can execute the following command:

```bash
go test ./internal/service/...  **for unit tests**
go test ./internal/repository/... **for integration tests**
```

## Performance Considerations

The current implementation for finding nearby taxis (`FindNearby` in `internal/repository/mongo_repo.go`) fetches all drivers from the database and calculates the distance in the application. This approach can be a performance bottleneck with a large number of drivers.

For a more scalable solution, it is recommended to use MongoDB's built-in geospatial queries. This can be achieved by:

1.  Creating a `2dsphere` index on the `location` field in the `drivers` collection.
2.  Using the `$near` or `$geoWithin` operators in  MongoDB query to efficiently find nearby drivers.
