# Anti-Gravity Fleet Manager

A lightweight, containerized full-stack application demonstrating a clean microservices architecture using GoLang, Angular, and Docker.

## Tech Stack

- **Backend:** GoLang with Gin web framework (RESTful API)
- **Frontend:** Angular 18 (Standalone Components)
- **Database:** In-memory store
- **Infrastructure:** Docker & Docker Compose

## Prerequisites

- [Docker Desktop](https://www.docker.com/products/docker-desktop/) installed on your machine.

## Getting Started

1. **Clone or download this repository.**
2. **Navigate to the root directory** (`fleet-manager`).
3. **Start the application** using Docker Compose:

   ```bash
   docker-compose up -d --build
   ```

4. **Access the Application**:
   - Frontend Dashboard: [http://localhost:8080](http://localhost:8080)
   - Backend API: [http://localhost:3000/api/vehicles/](http://localhost:3000/api/vehicles/)

## Features

- **Dashboard:** View the active fleet roster in a responsive data grid.
- **Manage Vehicles:** Add new vehicles to the fleet with their altitude, status, and propulsion levels.
- **Decommission:** Remove vehicles from the fleet.
- **Premium UI:** Glassmorphism design and a sleek dark theme.

## Project Structure

- `/backend`: Go application, Dockerfile, and models.
- `/frontend`: Angular frontend source, Dockerfile, and Nginx config.
- `docker-compose.yml`: Orchestrates both frontend and backend.
