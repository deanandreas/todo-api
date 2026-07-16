package server

import (
	"html/template"
	"net/http"
	"strconv"

	"todo_api/web"
)

// Route represents an API endpoint for our documentation
type Route struct {
	Method       string
	Status       string
	Path         string
	Description  string
	AuthRequired bool
	Summary      string
	RequestType  string // e.g. "JSON", "None"
	ResponseJSON string // Preformatted JSON string example
}

var apiRoutes = []Route{
	{
		Method:       "GET",
		Status:       "200 OK",
		Path:         "/",
		Summary:      "Home Route",
		Description:  "Health check and welcoming introduction to the API.",
		AuthRequired: false,
		RequestType:  "None",
		ResponseJSON: `{
	"data": {
		"greeting": "Welcome to TODO API, if you want the API DOCS change the end URL to api/v1",
	},
	"message": "Welcome data retrieved successfully",
	"ok": true
}`,
	},
	{
		Method:       "GET",
		Status:       "200 OK",
		Path:         "/health",
		Summary:      "Health Route",
		Description:  "Health check for database",
		AuthRequired: false,
		RequestType:  "None",
		ResponseJSON: `{
    "data": {
        "idle": "1",
        "in_used": "1",
        "is_healthy": "true",
        "max_idle_closed": "0",
        "max_lifetime_closed": "0",
        "open_connetions": "2",
        "status": "up",
        "wait_count": "0",
        "wait_duration": "0s"
    },
    "message": "System health data fatched successfully",
    "ok": true
}`,
	},
	{
		Method:       "POST",
		Status:       "201 Created",
		Path:         "/register",
		Summary:      "Register User",
		Description:  "Creates a new user account with an email and password.",
		AuthRequired: false,
		RequestType:  "JSON (full_name, email, password)",
		ResponseJSON: `{
    "data": {
        "token": "eyJ..."
        "user": {
            "id": "762ede7d-3a44-4716-8038-328323ad8ccf",
            "full_name": "name",
            "email": "email",
            "created_at": "2026-07-16T08:01:14.304281Z"
        }
    },
    "message": "user created sucessfully",
    "ok": true
}		`,
	},
	{
		Method:       "POST",
		Status:       "200 OK",
		Path:         "/login",
		Summary:      "User Login",
		Description:  "Authenticates a user and returns a secure JWT token.",
		AuthRequired: false,
		RequestType:  "JSON (email, password)",
		ResponseJSON: `{
    "data": {
        "token": "ejie.."
        "user": {
            "id": "762ede7d-3a44-4716-8038-328323ad8ccf",
            "full_name": "name",
            "email": "email",
            "created_at": "2026-07-16T08:01:14.304281Z"
        }
    },
    "message": "Login Successfully",
    "ok": true
}	`,
	},
	{
		Method:       "POST",
		Status:       "201 Creates",
		Path:         "/todos",
		Summary:      "Create Todo",
		Description:  "Creates a new task/to-do item.",
		AuthRequired: true,
		RequestType:  "JSON (title, description)",
		ResponseJSON: `{
    "data": {
        "id": "967ce2f1-5544-438e-9b4d-959d320631c5",
        "title": "api Docs",
        "description": "the description of my todo",
        "is_completed": false,
        "created_at": "2026-07-16T08:12:18.757122Z",
        "updated_at": "0001-01-01T00:00:00Z"
    },
    "message": "todo created successfully",
    "ok": true
}	`,
	},
	{
		Method:       "GET",
		Status:       "200 OK",
		Path:         "/todos",
		Summary:      "Get All Todos",
		Description:  "Retrieves all to-do items belonging to the authenticated user.",
		AuthRequired: true,
		RequestType:  "None (requires Authorization Header)",
		ResponseJSON: `{
    "data": [
        {
            "id": "967ce2f1-5544-438e-9b4d-959d320631c5",
            "title": "api Docs",
            "description": "the description of my todo",
            "is_completed": false,
            "created_at": "2026-07-16T08:12:18.757122Z",
            "updated_at": "2026-07-16T08:12:18.757122Z"
        },
        {
            "id": "b5718f42-fd34-4751-9cf2-9f3e38fade88",
            "title": "todo title",
            "description": "the description of my todo",
            "is_completed": false,
            "created_at": "2026-07-16T08:14:24.884856Z",
            "updated_at": "2026-07-16T08:14:24.884856Z"
        },
				.
				.
    ],
    "message": "todo fatched successfully",
    "ok": true
}	`,
	},
	{
		Method:       "GET",
		Status:       "200 OK",
		Path:         "/todos/{id}",
		Summary:      "Get All Todos",
		Description:  "Retrieves singl to-do item belonging to the authenticated user.",
		AuthRequired: true,
		RequestType:  "None (requires Authorization Header)",
		ResponseJSON: `{
    "data": {
            "id": "967ce2f1-5544-438e-9b4d-959d320631c5",
            "title": "api Docs",
            "description": "the description of my todo",
            "is_completed": false,
            "created_at": "2026-07-16T08:12:18.757122Z",
            "updated_at": "2026-07-16T08:12:18.757122Z"
        },
    "message": "todo fatched successfully",
    "ok": true
}	`,
	},
	{
		Method:       "PUT",
		Status:       "200 OK",
		Path:         "/todos/{id}",
		Summary:      "Update Todo",
		Description:  "update to-do's title and description",
		AuthRequired: true,
		RequestType:  "JSON (title, description)",
		ResponseJSON: `{
    "data": {
        "id": "967ce2f1-5544-438e-9b4d-959d320631c5",
        "title": "updated title",
        "description": "updated description",
        "is_completed": false,
        "created_at": "2026-07-16T08:12:18.757122Z",
        "updated_at": "0001-01-01T00:00:00Z"
    },
    "message": "to-do updated successfully",
    "ok": true
}	`,
	},
	{
		Method:       "PATCH",
		Path:         "/todos/{id}",
		Summary:      "Update Todo",
		Description:  "update to-do's title and description",
		AuthRequired: true,
		RequestType:  "JSON (title, description)",
		ResponseJSON: `{
    "data": {
        "id": "b5718f42-fd34-4751-9cf2-9f3e38fade88",
        "title": "update title",
        "description": "the description of my todo",
        "is_completed": false,
        "created_at": "2026-07-16T08:14:24.884856Z",
        "updated_at": "2026-07-16T13:39:36.121703Z"
    },
    "message": "todo ToggleTodo successfully",
    "ok": true
}`,
	},
	{
		Method:       "DELETE",
		Status:       "200 OK",
		Path:         "/todos/{id}",
		Summary:      "Delete Todo",
		Description:  "Permanently deletes a specific task by its ID.",
		AuthRequired: true,
		RequestType:  "URL Parameter {id}",
		ResponseJSON: `{
	"data": null,
	"message": "to-do deleted successfully",
	"ok": true
}
	`,
	},
}

func (s *Server) APIDocs(w http.ResponseWriter, r *http.Request) {
	temp, err := template.ParseFS(web.TemplatesFS, "templates/index.html")
	if err != nil {
		http.Error(w, "Template parsing error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := map[string]any{
		"Routes": apiRoutes,
	}
	_ = temp.Execute(w, data)
}

func (s *Server) RouteDetails(w http.ResponseWriter, r *http.Request) {
	indexStr := r.URL.Query().Get("index")
	idx, err := strconv.Atoi(indexStr)
	if err != nil || idx < 0 || idx >= len(apiRoutes) {
		http.Error(w, "Invalid route index", http.StatusBadRequest)
		return
	}

	tmpl, err := template.ParseFS(web.TemplatesFS, "templates/detail.html")
	if err != nil {
		http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	data := map[string]any{
		"Route": apiRoutes[idx],
	}
	_ = tmpl.Execute(w, data)
}
