# Redis Bloom Filter for Film ID Lookup

## Overview

This project implements a **Bloom filter** using **Redis Stack** and **Go** to efficiently manage and query film IDs, simulating a movie booking system. A Bloom filter is a probabilistic data structure that checks if an item might exist in a set, optimizing performance by reducing unnecessary database calls. The application adds a predefined set of film IDs to the Bloom filter and tests for existence, including scenarios to demonstrate **false positives** (where a non-existent item appears to exist due to hash collisions). This project showcases scalable system design, Redis integration, and probabilistic data structures for real-world use cases.

## Features

- **Bloom Filter Initialization**: Creates a Bloom filter in Redis Stack with configurable error rate (1%) and capacity (20 to force false positives).
- **Film ID Management**: Adds film IDs (`film1` to `film10`) from an in-memory store to the Bloom filter.
- **Efficient Lookups**: Tests if films exist in the Bloom filter, avoiding costly database queries for non-existent items.
- **False Positive Testing**: Tests multiple non-existent films (`film11` to `film100`) to demonstrate Bloom filter collisions.
- **Robust Error Handling**: Includes connection retries and timeout handling for Redis connectivity.
- **Dockerized Environment**: Uses the `redis/redis-stack:latest` Docker image for easy setup and reliable RedisBloom module support.

## Tech Stack

- **Go**: Backend logic for Bloom filter operations and Redis integration.
- **Redis Stack**: Provides the RedisBloom module for Bloom filter functionality.
- **Docker**: Runs Redis Stack in a container for portability and consistency.
- **go-redis/v9**: Go library for interacting with Redis.
- **Windows**: Development and runtime environment (compatible with WSL2).

## Prerequisites

- **Go**: Version 1.18 or higher.
- **Docker Desktop**: Installed and running on Windows.
- **Git**: For cloning the repository.

## Setup Instructions

1. **Clone the Repository**:
   ```bash
   git clone https://github.com/yeshu2004/redis-bloom-filter
   cd redis-bloom-filters
   ```

2. **Install Go Dependencies**:
   ```bash
   go mod tidy
   go get github.com/redis/go-redis/v9
   ```

3. **Set Up Redis Stack with Docker**:
   - Pull the Redis Stack image:
     ```bash
     docker pull redis/redis-stack:latest
     ```
   - Run the Redis Stack container:
     ```bash
     docker run -d -p 6379:6379 --name redis-stack redis/redis-stack:latest
     ```
   - Verify the container is running:
     ```bash
     docker ps
     ```

4. **Clear Existing Bloom Filter (if needed)**:
   - Connect to Redis:
     ```bash
     docker exec -it redis-stack redis-cli
     ```
   - Delete the `film_bf` key:
     ```bash
     127.0.0.1:6379> DEL film_bf
     ```

## Usage

1. **Run the Application**:
   ```bash
   go build
   make run
   ```
   - Alternatively, run directly:
     ```bash
     go run main.go
     ```

2. **Expected Output**:
   ```
   Redis connection successful
   Successfully initialized Bloom filter: film_bf
   Added film1 to Bloom filter
   ...
   Added film10 to Bloom filter
   Added all elements to the Bloom filter
   film1 exists in the Bloom filter and is in filmStore (true positive)
   Bloom filter search completed successfully
   film15 does not exist in the Bloom filter
   ...
   filmX might exist in the Bloom filter but is NOT in filmStore (FALSE POSITIVE)
   ...
   All working
   ```

3. **Verify False Positives**:
   - Check a suspected false positive (e.g., `film12`):
     ```bash
     docker exec -it redis-stack redis-cli
     127.0.0.1:6379> BF.EXISTS film_bf film12
     ```
     - If `(integer) 1` is returned for a film not in `filmStore`, it’s a false positive.

## Design Choices

- **Bloom Filter**: Chosen for its space efficiency and ability to quickly rule out non-existent films, reducing database queries.
- **Small Capacity (20)**: Used to increase the fill rate (10 films) and demonstrate false positives for educational purposes.
- **Redis Stack**: Provides the RedisBloom module, ensuring robust support for `BF.RESERVE` and `BF.EXISTS` commands.
- **Connection Retries**: Implements retry logic in `RedisInit` to handle transient `i/o timeout` errors.
- **Go**: Leverages Go’s simplicity and concurrency for efficient Redis interactions.

## Future Enhancements

- **Dynamic Film Addition**: Allow adding films dynamically via an API or user input.
- **Persistence**: Store film data in a database (e.g., PostgreSQL) for real-world use.
- **More Test Cases**: Expand testing to include thousands of films to simulate production loads.
- **Monitoring**: Add metrics for Bloom filter performance (e.g., false positive rate, query latency).
- **Configuration**: Make error rate and capacity configurable via environment variables.

## Troubleshooting

- **Connection Errors**:
  - Ensure the Docker container is running:
    ```bash
    docker ps
    docker start redis-stack
    ```
  - Check firewall settings:
    ```bash
    netsh advfirewall firewall add rule name="Redis 6379" dir=in action=allow protocol=TCP localport=6379
    ```
- **Bloom Filter Errors**:
  - Clear the existing filter:
    ```bash
    docker exec -it redis-stack redis-cli
    127.0.0.1:6379> DEL film_bf
    ```
  - Verify Bloom filter details:
    ```bash
    127.0.0.1:6379> BF.INFO film_bf
    ```
- **No False Positives**:
  - Reduce capacity further (e.g., to 10) or test more films (e.g., `film101` to `film200`).

## License

This project is licensed under the MIT License. See the [LICENSE](LICENSE) file for details.

## Acknowledgments

- **RedisBloom**: For providing the Bloom filter module.
- **Go-Redis**: For the robust Go client library.
- **Docker**: For simplifying Redis Stack deployment.