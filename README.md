# Groupie Tracker

## Objectives

**Groupie Tracker** is a web application written in Go that consumes a provided API to display information about music bands and artists. The project focuses on data manipulation, visualization, and client-server interactions.

---

## API Structure

The API is divided into four parts:

- **artists**: Information about bands/artists (name, image, year of creation, first album date, members).
- **locations**: Last and/or upcoming concert locations.
- **dates**: Last and/or upcoming concert dates.
- **relation**: Links between artists, dates, and locations.

---

## Features

- Fetches and manipulates data from the API.
- Displays band and artist information in a user-friendly way (cards, lists, pages, etc.).
- Visualizes events and actions (client-server interactions).
- Handles errors gracefully—no server or page crashes.
- Clean, maintainable Go code following best practices.
- Unit tests recommended for core logic.

---

## Usage

1. **Clone the repository:**
   ```sh
   git clone https://github.com/psychopomp3/groupie-tracker.git
   cd groupie-tracker
   ```

2. **Run the server:**
   ```sh
   go run main.go
   ```
   The server will start on [http://localhost:8083](http://localhost:8083).

3. **Open your browser:**  
   Visit [http://localhost:8083](http://localhost:8083) to use the website.

---

## Project Structure

```
groupie-tracker/
├── go.mod                # Go module file
├── main.go                # Entry point, server setup, routing
├── api/                   # API data fetching and manipulation
│   ├── fetchartists.go
│   ├── fetchdates.go
│   ├── fetchgeoloc.go
│   ├── fetchlocations.go
│   ├── fetchlocationsSearch.go
│   └── fetchrelations.go
├── handlers/              # HTTP handlers (pages, errors, logic)
│   ├── artist.go
│   ├── error.go
│   └── index.go
├── templates/             # HTML templates and static assets
│   ├── artist.html
│   ├── error.html
│   ├── index.html
│   └── assets/
│       ├── css/
│       ├── font/
│       └── img/
└── README.md
```

---

## Instructions

- The backend **must be written in Go** (no external packages).
- The website and server **must not crash** at any time.
- All pages must work correctly and handle errors gracefully.
- Follow Go best practices for code structure and clarity.
- **Unit tests** are recommended for your core logic.

---

## Learning Goals

- Data manipulation and storage in Go.
- Working with JSON files and formats.
- Building and rendering HTML templates.
- Creating and visualizing events/actions (client-server).
- Understanding RESTful APIs and client-server communication.

---

## License

This project is for educational purposes.
