# Eigen Pustaka

Eigen Pustaka is a modern web-based application designed for searching and reading books. It leverages advanced algorithms like Latent Semantic Analysis (LSA) for text-based search and Principal Component Analysis (PCA) for image-based search, providing a robust and efficient user experience.

## Features

-   **Text Search (LSA)**: Search for books by title, author, or synopsis using Latent Semantic Analysis for relevant results.
-   **Image Search (PCA)**: Search for books by uploading a cover image, utilizing Principal Component Analysis for image recognition.
-   **Book Reader**: Read available books directly within the application with a comfortable reading interface.
-   **Responsive Design**: A modern, responsive user interface built with React and Tailwind CSS.
-   **Dark Mode**: Sleek dark theme for comfortable viewing.

## Tech Stack

-   **Frontend**: React, Vite, TypeScript, Tailwind CSS
-   **Backend**: Go (Golang), Gin Framework
-   **Data**: JSON-based data storage

## Prerequisites

Before running the application, ensure you have the following installed:

-   [Go](https://go.dev/dl/) (version 1.25 or higher)
-   [Node.js](https://nodejs.org/) (version 18 or higher)
-   [Docker](https://www.docker.com/) (Optional, for containerized deployment)

## Installation & Running

### Option 1: Running Locally

#### 1. Clone the Repository

```bash
git clone https://github.com/IRK-23/algeo2-rabudaya.git
cd algeo2-rabudaya
```

#### 2. Backend Setup

Navigate to the server directory and run the Go server:

```bash
cd src/server
go mod tidy
go run main.go utils.go
```

The server will start on `http://localhost:8080` (or the port specified in your configuration).

#### 3. Frontend Setup

Open a new terminal, navigate to the client directory, install dependencies, and start the development server:

```bash
cd src/client
npm install
npm run dev
```

The frontend will start on `http://localhost:5173`.

### Option 2: Running with Docker

If you have Docker installed, you can run the entire application using Docker Compose:

```bash
docker-compose up --build
```

This command will build and start both the backend and frontend containers. Access the application at `http://localhost:5173`.

## Project Structure

```
root
├── data            # Application data and datasets
├── docs            # Documentation and reports
├── src
│   ├── client      # Frontend React application
│   └── server      # Backend Go application
├── test            # Test cases
├── docker-compose.yml # Docker composition file
└── README.md       # Project documentation
```

## License

This project is licensed under the MIT License - see the [LICENSE](LICENSE) file for details.
