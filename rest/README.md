REST
---

REST Module allows you to quickly build controller based RESTful APIs. It's built on top of the `net/http` std lib multiplexer, so no additional dependencies are required.

## Quick Start
Turn any struct into a REST controller by embedding the base `rest.Controller` struct. The embedded controller implements the `RestHandler` interface, whose CRUD methods are mapped to request paths. To implement custom CRUD handlers, override the interface methods like in the example.

Check out the [examples](https://github.com/AstroSynapseLab/sdk/tree/master/rest/examples) for more working examples.

### Install
```shell
go get github.com/AstroSynapseLab/sdk/rest@v0.0.1
```

### Usage
```go
package main

import (
	"fmt"
	"net/http"

	"github.com/AstroSynapseLab/sdk/rest"
)

func main() {
	router := rest.NewRouter()

	apiRouter := router.RoutePrefix("/api")

	apiRouter.Route("/users").Controller(NewUsersController(router))

	err := http.ListenAndServe(":8080", router)
	if err != nil {
		fmt.Println(err)
	}
}

type UsersController struct {
	rest.Controller
}

func NewUsersController(router *rest.Router) *UsersController {
	return &UsersController{
		Controller: rest.New(router),
	}
}

// Mapped to POST /api/users
func (ctrl *UsersController) Create(session *rest.Session) {
	fmt.Println("UsersController::Create")
}

// Mapped to GET /api/users/{id}
func (ctrl *UsersController) Read(session *rest.Session) {
	fmt.Println("UsersController::Read")
}

// Mapped to GET /api/users
func (ctrl *UsersController) ReadAll(session *rest.Session) {
	fmt.Println("UsersController::ReadAll")
}

// Mapped to PUT /api/users/{id}
func (ctrl *UsersController) Update(session *rest.Session) {
	fmt.Println("UsersController::Update")
}

// Mapped to DELETE /api/users/{id}
func (ctrl *UsersController) Destroy(session *rest.Session) {
	fmt.Println("UsersController::Destroy")
}
```

`Router` implements `http.Handler`, so pass the router itself to `http.ListenAndServe`. Passing `router.Mux` would skip middlewares and strict slash handling.

## Controllers

Rest module comes with 3 controllers you can use.

- `Controller` - The base controller, embed it to turn a struct into a `RestHandler`.
- `RestController` - Register handlers directly on the router, without a route or a struct.
- `CRUD[T]` - A ready made `RestHandler` backed by a `crud.Repository[T]`.

### RestController

```go
func main() {
	router := rest.NewRouter()

	ctrl := rest.NewController(router)

	ctrl.Get("/hello", func(session *rest.Session) {
		fmt.Fprintf(session.Response, "Hello World!")
	})

	ctrl.Get("/check/", func(session *rest.Session) {
		fmt.Fprintf(session.Response, "Route is healthy!")
	})

	ctrl.Post("/create", func(session *rest.Session) {
		fmt.Fprintf(session.Response, "Post route is working!")
	})

	ctrl.Put("/update", func(session *rest.Session) {
		fmt.Fprintf(session.Response, "Put route is working!")
	})

	ctrl.Delete("/delete", func(session *rest.Session) {
		fmt.Fprintf(session.Response, "Delete route is working!")
	})

	http.ListenAndServe(":8080", router)
}
```

`RestController` paths are registered as given. They do not use route paths or prefixes.

### (Base) Controller

Base controller is the default implementation of the `RestHandler` interface. Its methods are empty.

```go
type RestHandler interface {
	Run()
	Create(*Session)
	Read(*Session)
	ReadAll(*Session)
	Update(*Session)
	Destroy(*Session)
}
```

When a controller is attached with `router.Route(path).Controller(ctrl)`, `Run()` is called first and the default methods are mapped after it:

| Method | Path |
| --- | --- |
| `Create` | `POST {path}` |
| `ReadAll` | `GET {path}` |
| `Read` | `GET {path}/{id}` |
| `Update` | `PUT {path}/{id}` |
| `Destroy` | `DELETE {path}/{id}` |

Every controller should embed `rest.Controller` to become the handler for REST requests. There are 2 general ways you can use it.

Use the default methods (Create, Read, ReadAll, Update, Destroy):

```go
type UsersController struct {
	rest.Controller
}

func NewUsersController(router *rest.Router) *UsersController {
	return &UsersController{
		Controller: rest.New(router),
	}
}

// Mapped to POST /api/users
func (ctrl *UsersController) Create(session *rest.Session) {
	fmt.Println("UsersController::Create")
}

// Mapped to GET /api/users/{id}
func (ctrl *UsersController) Read(session *rest.Session) {
	fmt.Println("UsersController::Read")
}

// Mapped to GET /api/users
func (ctrl *UsersController) ReadAll(session *rest.Session) {
	fmt.Println("UsersController::ReadAll")
}

// Mapped to PUT /api/users/{id}
func (ctrl *UsersController) Update(session *rest.Session) {
	fmt.Println("UsersController::Update")
}

// Mapped to DELETE /api/users/{id}
func (ctrl *UsersController) Destroy(session *rest.Session) {
	fmt.Println("UsersController::Destroy")
}
```

Use `Run()` to define custom routes and handlers. Routes defined in `Run()` are appended to the controller route path. A custom route with the same method and path as a default route replaces the default one.

```go
type UsersController struct {
	rest.Controller
}

func NewUsersController(router *rest.Router) *UsersController {
	return &UsersController{
		Controller: rest.New(router),
	}
}

func (ctrl *UsersController) Run() {
	// Replaces the default ReadAll mapping for GET /api/users
	ctrl.Get("/", ctrl.GetUsers)
}

func (ctrl *UsersController) GetUsers(session *rest.Session) {
	fmt.Println("UsersController::GetUsers")
}
```

The `Run()` method is inspired by the Ruby Sinatra framework and allows you to define your routing in a more DSL way.
Build your API using only the `Run()` method and the Get, Post, Put and Delete handlers.

```go
func (ctrl *UsersController) Run() {
	ctrl.Get("/", func(session *rest.Session) {
		fmt.Println("UsersController::GetUsers")
	})

	ctrl.Get("/{id}", func(session *rest.Session) {
		fmt.Println("UsersController::GetUser")
	})

	ctrl.Post("/", func(session *rest.Session) {
		fmt.Println("UsersController::CreateUser")
	})

	ctrl.Put("/{id}", func(session *rest.Session) {
		fmt.Println("UsersController::UpdateUser")
	})

	ctrl.Delete("/{id}", func(session *rest.Session) {
		fmt.Println("UsersController::DeleteUser")
	})
}
```

`ctrl.Get`, `ctrl.Post`, `ctrl.Put` and `ctrl.Delete` on the base `Controller` register against the current route, so call them from `Run()`. Use `RestController` for routes that don't belong to a controller.

### CRUD Controller

`CRUD[T]` embeds `rest.Controller` and implements the default methods with a `crud.Repository[T]`:

```go
type CRUD[T any] struct {
	Controller
	Repository crud.Repository[T]
}

func NewCRUDController[T any](router *Router, repo crud.Repository[T]) CRUD[T]
```

| Method | Path | Behaviour |
| --- | --- | --- |
| `Create` | `POST {path}` | Decodes the JSON body into `T`, responds `201` with the created record. |
| `ReadAll` | `GET {path}` | Responds `200` with all records. |
| `Read` | `GET {path}/{id}` | Responds `200` with the record, `404` if not found. |
| `Update` | `PUT {path}/{id}` | Decodes the JSON body into `T`, responds `200` with the updated record. |
| `Destroy` | `DELETE {path}/{id}` | Responds `200` when deleted. |

Any type that implements `crud.Repository[T]` works, ie. the GORM repository from the `crud` module:

```go
package main

import (
	"net/http"

	"github.com/AstroSynapseLab/sdk/crud/database"
	"github.com/AstroSynapseLab/sdk/crud/database/adapters"
	"github.com/AstroSynapseLab/sdk/crud/orms/gorm"
	"github.com/AstroSynapseLab/sdk/rest"
)

type User struct {
	ID       uint   `json:"id"`
	Username string `json:"username"`
}

func main() {
	db := database.New(adapters.NewSQLite(database.WithDSN("sqlite.db")))
	users := gorm.NewRepository[User](db)

	router := rest.NewRouter()

	// Routed to /api/users
	router.API().Route("/users").Controller(rest.NewCRUDController[User](router, users))

	http.ListenAndServe(":8080", router)
}
```

The type parameter can't be inferred from the repository, so pass it explicitly: `rest.NewCRUDController[User](router, users)`.

## Routing

Group and route the requests under a common path to your controller struct.

```go
router.Route("/users").Controller(NewUsersController(router))
```

Now all the requests with the `/users` path prefix will be routed to the `UsersController` controller, and all the routes in the controller
will append to `/users` with default or custom routes defined in the controller.

### Path Prefix
If you need an additional prefix for the routes use the `RoutePrefix()` method.

```go
apiRouter := router.RoutePrefix("/api")

// Routed to /api/users
apiRouter.Route("/users").Controller(NewUsersController(router))
```

To group and version API routes use `API()`. Without arguments it sets the `/api` prefix, with a version it sets `/api/{version}`:

```go
apiRouter := router.API("v1")

// Routed to /api/v1/users
apiRouter.Route("/users").Controller(NewUsersController(router))
```

`RoutePrefix()` and `API()` set the prefix on the router and return the same router, so the prefix applies to all routes added after the call until it is changed again.

### Middlewares

REST supports middleware that can be used to intercept and modify the request and response. A middleware is any `func(http.Handler) http.Handler`.

```go
router.Use(Logger)

router.Route("/users").Controller(NewUsersController(router))

func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Println("Running Logger Middleware for Request: ", r.URL.Path)
		next.ServeHTTP(w, r)
	})
}
```

Each `Use()` wraps the current handler, so the last middleware added runs first.

### Strict Slash
Strict slash is enabled by default. Use `router.StrictSlash(false)` to disable it.

```go
router.StrictSlash(false)
```

Strict slash is true:

- Trailing slashes are stripped from incoming request paths before routing, so a request to `/api/users/` is served by `/api/users`. There is no redirect.
- Trailing slashes are trimmed from paths registered with `Get`, `Post`, `Put` and `Delete`, so `ctrl.Get("/check/", ...)` is registered as `/check`.

Strict slash is false:

- Request and registered paths are left intact, and `/users` and `/users/` are different paths. You need to handle the trailing slash manually.

Paths passed to `router.Route()` are never trimmed, so define them without a trailing slash.

### Routes
REST module comes with the `Routes` interface that allows loading controller routes and middlewares anywhere in the codebase by implementing the interface.

```go
type Routes interface {
	LoadRoutes(*Router)
	LoadMiddleware(*Router)
}
```
Ie. `routes.go`:

```go
package main

import (
	"fmt"

	"github.com/AstroSynapseLab/sdk/rest"
)

type Routes struct{}

func NewRoutes() *Routes {
	return &Routes{}
}

var _ rest.Routes = &Routes{}

func (routes *Routes) LoadRoutes(router *rest.Router) {
	// router.API() will add a prefix /api to all subsequent routes.
	// It also allows you to set a version, for example router.API("v1"),
	// in which case the final path prefix will be /api/v1
	apiRouter := router.API()

	apiRouter.Route("/posts").Controller(NewPostsController(router))

	fmt.Println("Current route final path: ", apiRouter.CurrentRoute.FinalPath)
}

func (routes *Routes) LoadMiddleware(router *rest.Router) {
	router.Use(
		Logger,
		Auth,
	)
}
```

`main.go`

```go
func main() {
	fmt.Println("Spinning up server...")
	router := rest.NewRouter()
	routes := NewRoutes()

	router.Load(routes)

	fmt.Println("Server running on port 8080")
	err := http.ListenAndServe(":8080", router)
	if err != nil {
		fmt.Println(err)
	}
}
```

### Session
The REST session is a decorator around `http.Request` and `http.ResponseWriter` that keeps the data and some useful methods for the current request in a single REST session.

```go
type Session struct {
	JsonDecoder *json.Decoder
	Request     *http.Request
	Response    http.ResponseWriter
}
```
Session allows fetching path values from the request. It is also used to decode incoming request bodies and to format JSON responses with a proper status code.

```go
ctrl.Post("/users/create", func(session *rest.Session) {
	fmt.Println("UsersController::Create")
	var requestBody struct {
		Username string `json:"username"`
		Password string `json:"password"`
	}

	err := session.JsonDecode(&requestBody)
	if err != nil {
		session.SetStatus(http.StatusBadRequest)
		return
	}

	if requestBody.Password == "" || requestBody.Username == "" {
		session.SetStatus(http.StatusBadRequest)
		return
	}

	var responseJson struct {
		Status bool   `json:"status"`
		Msg    string `json:"msg"`
	}

	responseJson.Status = true
	responseJson.Msg = fmt.Sprintf("User %s created", requestBody.Username)

	session.JsonResponse(http.StatusOK, responseJson)
})
```

`session.GetID()` - returns the `{id}` path value as `uint`. Pass a key to read another path value. Returns `0` if the value is not a valid number.

```go
ctrl.Get("/{id}/posts/{post}", func(session *rest.Session) {
	userID := session.GetID()
	postID := session.GetID("post")
	fmt.Println(userID, postID)
})
```

- set the response status - `session.SetStatus(status)`
- set a response header - `session.SetHeader(key, value)`
- respond with JSON and set Content-Type `application/json` - `session.JsonResponse(status, data)`
- decode the JSON request body - `session.JsonDecode(&value)`
- fetch path parameters - `session.GetParam("paramName")`

Fetch common params like `slug` or `uuid`:

```go
ctrl.Get("/{uuid}/posts/{slug}", func(session *rest.Session) {
	userUUID := session.GetUUID()
	postSlug := session.GetSlug()
	fmt.Println(userUUID, postSlug)
})
```
