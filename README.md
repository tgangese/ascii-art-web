
# ASCII Art Web

## Description

ASCII Art Web is a web application written in Go that generates ASCII art from user-provided text. The application allows users to choose between three different banner styles:

* standard
* shadow
* thinkertoy

The project provides a graphical web interface where users enter text, select a banner style, and generate the corresponding ASCII art.

## Project Structure
```
ascii-art-web/
│
├── ascii/
│   ├── banner.go
│   ├── generator.go
│   ├── render.go
│   ├── split.go
│   └── validate.go
│
├── banners/
│   ├── standard.txt
│   ├── shadow.txt
│   └── thinkertoy.txt
│
├── templates/
│   ├── index.html
│   └── result.html
│
├── handler.go
├── main.go
├── go.mod
└── README.md
```

## Authors

* GANGASE TERKULA

## Usage

### Clone the repository

```bash
git clone <repository-url>
cd ascii-art-web
```

### Run the application

```bash
go run .
```

The server will start on:

```
http://localhost:8080
```

Open your browser and visit:

```
http://localhost:8080
```

Enter your text, choose a banner style, and click **Generate** to view the ASCII art.

## HTTP Endpoints

### GET /

Displays the home page containing:

* Text input field
* Banner selection
* Generate button

### POST /ascii-art

Receives:

* User text
* Selected banner

The server generates the ASCII art and displays the result on a separate result page.

## HTTP Status Codes

The application returns the following HTTP status codes:

| Status Code               | Description                       |
| ------------------------- | --------------------------------- |
| 200 OK                    | Request completed successfully    |
| 400 Bad Request           | Missing or invalid user input     |
| 404 Not Found             | Template or banner file not found |
| 500 Internal Server Error | Unexpected server error           |


## Implementation Details

The project is divided into separate components:

### main.go

* Starts the HTTP server
* Registers application routes

### handler.go

Acts as the bridge between the browser and the ASCII package.

Responsibilities include:

* Receiving HTTP requests
* Reading form data
* Loading the selected banner
* Calling the ASCII generator
* Rendering HTML templates
* Returning appropriate HTTP status codes

### ascii package

Responsible for generating the ASCII art.

Files include:

* **banner.go** — Loads banner files into memory.
* **generator.go** — Coordinates the ASCII generation process.
* **render.go** — Builds the ASCII representation line by line.
* **split.go** — Splits input into separate lines.
* **validate.go** — Validates user input.

### templates

* **index.html** — Displays the input form.
* **result.html** — Displays the generated ASCII art.

### banners

Contains the ASCII font files:

* standard.txt
* shadow.txt
* thinkertoy.txt

## Algorithm

1. The user opens the home page (`GET /`).
2. The user enters text and selects a banner.
3. The browser sends a `POST /ascii-art` request.
4. The server reads the submitted form values.
5. The selected banner file is loaded.
6. The ASCII package generates the ASCII representation.
7. The generated ASCII art is passed to the HTML template.
8. The result page displays the generated ASCII art.
