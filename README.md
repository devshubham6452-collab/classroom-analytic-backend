# Classroom Analytics Backend

This is the backend service for the Classroom Analytics application. It provides RESTful APIs for managing schools, classrooms, users, quizzes, questions, responses, and events. The backend is built with Go and uses MySQL as the database.

## Features
- User, classroom, and school management
- Quiz and question creation
- Student responses and analytics
- Event tracking
- Health checks

## Project Structure
```
go.mod
go.sum
README.md
api/
  controller/
    ping.go
    notebook_app.go
    whiteboard_app.go
app/
  paths.go
  server.go
service/
  main.go
schema/
  models/
    requests.go
  db_schema.sql
initconfig/
  config/
    config.yaml
    init.go
  db/
    db.go
internal/
  integration/
    db/
      repository_interface.go
      models/
        models.go
      mysqlclient/
        connection.go
        repository.go
```

## Getting Started

### Prerequisites
- Go 1.20+
- MySQL 8+

### Configuration
Edit the database and other settings in `initconfig/config/config.yaml`.

### Running the Application
```bash
go run service/main.go
```

### API Endpoints
- Health: `/ping`
- Notebooks: `/api/notebook`
- Whiteboard: `/api/whiteboard`
- Quizzes, Questions, Responses: `/api/quiz`, `/api/question`, `/api/response`

## Database Migrations
The application auto-migrates models on startup using GORM.

## Contributing
Pull requests are welcome. For major changes, please open an issue first to discuss what you would like to change.

## License
[MIT](LICENSE)