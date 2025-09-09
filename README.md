# Groupie Tracker

## Objectives

**Groupie Tracker** is a web application written in Go that consumes a provided API to display information about music bands and artists. The project focuses on data manipulation, visualization, and client-server interactions.

You must follow the same principles as the first subject.

---

## Search Bar Objectives

The search bar is a key feature of Groupie Tracker. It allows users to search for any attribute in the data system, including:

- **Artist/Band name**
- **Members**
- **Locations**
- **First album date**
- **Creation date**

**Requirements:**
- The search must be **case-insensitive**.
- The search bar must provide **typing suggestions** as the user writes.
- Each suggestion must display the **type** of the search case (e.g., "Phil Collins - member", "Phil Collins - artist/band").
- Suggestions update dynamically as the user types.

**Example:**  
If the user types "phil", suggestions like "Phil Collins - member" and "Phil Collins - artist/band" should appear.

---

## Features

- Fetches and manipulates data from the API.
- Displays band and artist information in a user-friendly way (cards, lists, pages, etc.).
- Visualizes events and actions (client-server interactions).
- Handles errors gracefully—no server or page crashes.
- Clean, maintainable Go code following best practices.
- Unit tests recommended for core logic.
- Advanced search bar with live suggestions and type identification.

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
├── main.go               # Entry point, server setup, routing
├── api/                  # API data fetching and manipulation
│   ├── fetchartists.go
│   ├── fetchdates.go
│   ├── fetchgeoloc.go
│   ├── fetchlocations.go
│   ├── fetchlocationsSearch.go
│   └── fetchrelations.go
├── handlers/             # HTTP handlers (pages, errors, logic)
│   ├── artist.go
│   ├── error.go
│   └── index.go
├── templates/            # HTML templates and static assets
│   ├── artist.html
│   ├── error.html
│   ├── index.html
│   └── assets/
│       ├── css/
│       ├── font/
│       ├── img/
│       └── js/
└── README.md
```

---

## Instructions

- The backend **must be written in Go**.
- Only the **standard Go packages** are allowed.
- The website and server **must not crash** at any time.
- All pages must work correctly and handle errors gracefully.
- Follow Go best practices for code structure and clarity.
- **Unit tests** are recommended for your core logic.

---

## License

This project is for educational purposes.
