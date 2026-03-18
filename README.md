# URL Shortener — Backend

This is the backend for my URL Shortener project built with Go.
I used only the standard library, no frameworks like Gin or Echo.
Data is stored in memory using a map, so no database setup needed.

## What it does
- Takes a long URL and returns a short one
- Supports custom short codes (e.g. /mylink)
- Tracks how many times each link was clicked
- You can delete links you don't need anymore

## How to run
Make sure you have Go installed, then:

    go run .

The server will start at http://localhost:8080

## Endpoints
- POST /api/shorten — create a short link
- GET /api/urls — see all links
- GET /{code} — get redirected to the original URL
- DELETE /api/urls/{id} — delete a link

## Folder structure
- main.go — starts the server
- handlers/ — handles each API request
- storage/ — stores data in memory
- models/ — defines the URL structure

## Frontend
https://github.com/imerone/urlshortfront
