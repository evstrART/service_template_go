# Kvadra ID middleware for Fiber

## What is it?

It's a middleware for checking an access token in Kvadra ID and getting UserID using gRPC.

## Usage

You need to create a kvadraid.AuthInfo and provide it in the middleware.

Settings of middleware:

- RequestID. Your request ID for monitoring.
- AuthURL. URL of Kvadra ID service.
- TokenLocation. A place where your access token will be searched. Use package consts: HEADER, COOKIES, QUERY, PARAM.
- AuthScheme. Using only in headers. Default: Bearer
- FieldName. Using only in cookies, query and param. Used as name of cookie, query parameter or route parameter

Also you need to provide logger and gRPC connection.

## Example

```go
import (
    "b.yadro.com/kos/kc_go_kit/rest/nitki/auth"
)

func main(){
    connection, err := grpc.Dial("grpc/url", grpc.WithTransportCredentials(insecure.NewCredentials()))
    if err != nil {
    return "", err
    }
    // it's just example. Place management of connection in main.go/inject
    defer connection.Close()
    
    middleware := auth.New(
        gRPCConnection,
        kvadraId.AuthInfo{
        RequestID:     "0",
        AuthScheme:    "Bearer",
        TokenLocation: kvadraId.HEADER,
    })
    
    fiber.App().Use("my/path", middleware.Get)
}
```

Then if auth is successful, you can get UserID from fiber context.

```go
import (
    "b.yadro.com/kos/kc_go_kit/rest/auth"
)


func nextRouter(ctx *fiber.Ctx) error {
	userID := ctx.Locals(auth.UserIDCtx)
	if userID.(string) == "" {
		ctx.Status(fiber.StatusUnauthorized).JSON("userID is not in context!")
	}
	// DO YOUR HANDLER LOGIC HERE
	return nil
}
```

## Embed authCheck to your middleware

If you need more control over authCheck, you can embed it to your middleware.

As an example, you can use implementation of kvadraid.Middleware.Get(). It's a middleware that uses authCheck.
