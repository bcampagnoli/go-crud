# go-crud 🚀

A simple CRUD API built in Golang demonstrating core backend
fundamentals --- routing, HTTP handlers, and basic database operations
(Create, Read, Update, Delete). This project serves as a minimal web
service to perform CRUD operations on a chosen entity (e.g., users,
books, items).

------------------------------------------------------------------------

## Overview

This repository contains a minimal Go REST API that provides basic CRUD
endpoints without heavy frameworks. It was developed to learn and
practice how HTTP servers, routing, and database interaction works in
Go.

------------------------------------------------------------------------

## Features

-   Create new records
-   Retrieve all or single records
-   Update existing records
-   Delete records
-   Simple routing
-   RESTful API design

------------------------------------------------------------------------

## Tech Stack

-   Go (1.x)
-   JSON for request/response
-   Relational or file-based database (depending on configuration)

------------------------------------------------------------------------

## Installation

### Clone the repository

git clone https://github.com/bcampagnoli/go-crud.git cd go-crud

### Install dependencies

go mod tidy

------------------------------------------------------------------------

## Running the Application

go run main.go

By default, the API runs at:

http://localhost:8080

------------------------------------------------------------------------

## Example Endpoints

  Method   Endpoint       Description
  -------- -------------- ---------------------
  POST     /entity        Create new record
  GET      /entity        List all records
  GET      /entity/{id}   Get record by ID
  PUT      /entity/{id}   Update record by ID
  DELETE   /entity/{id}   Delete record by ID

------------------------------------------------------------------------

## Project Structure
```bash
go-crud/
├── main.go
├── controllers/
├── models/
├── routes/
├── go.mod
└── README.md
```

------------------------------------------------------------------------

## Future Improvements

-   Input validation
-   Authentication (JWT)
-   Pagination
-   Docker support
-   Swagger documentation

------------------------------------------------------------------------

## License

This project is licensed under the MIT License.

------------------------------------------------------------------------

## Author

Developed by Bruno Campagnoli.
