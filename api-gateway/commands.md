Generate Swagger:

```
swag init -g cmd\main.go --dir .\
```

Testing Commands:

```
go test -coverpkg=./handler -coverprofile=handler.out ./handler
go test -coverpkg=./model -coverprofile=model.out ./model
go test -coverpkg=./route -coverprofile=route.out ./route
go test -coverpkg=./util -coverprofile=util.out ./util
```