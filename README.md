# GoLearn app

A simple interactive app to help learn GoLang from scratch. This project features lessons and an interactive quiz to test your Go knowledge.

## Prerequisites

Before you begin, ensure you have the following installed:
- [Go](https://go.dev/doc/install) (version 1.24.3 or higher recommended)

## Setup and Installation

1.  **Clone the repository:**
    ```bash
    git clone https://github.com/your-username/go-learn-app.git
    cd go-learn-app
    ```

2.  **Install dependencies:**
    This project uses the Go standard library, so no external Go modules are required. However, you can ensure your environment is ready by running:
    ```bash
    go mod download
    ```

## Running the Application

To start the server, run the following command from the root of the project:

```bash
go run cmd/server/main.go
```

Once the server is running, you can access the application by navigating to `http://localhost:8080` in your web browser.

## Project Structure

- `cmd/server/main.go`: The entry point of the application.
- `static/`: Contains static assets like CSS, JavaScript, and images.
- `templates/`: Contains HTML templates for the application.
- `go.mod`: Go module definition.

## Features

- **Interactive Lessons**: Learn about Go variables, loops, and more.
- **Go Quiz**: Test your knowledge with an interactive quiz.
- **Responsive Design**: A clean and simple UI built with CSS and HTML templates.
