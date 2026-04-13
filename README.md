# practice-8

Go unit-testing assignment implementation:

- Step 1/2 basics: `Add` with `TestAdd`
- Task 1: `Subtract` table-driven tests, `Divide` success + division by zero
- Task 2: repository + gomock mock + `UserService` tests for register/update/delete flows
- Task 3: `ExchangeService.GetRate` tested with `net/http/httptest`

## Project structure

- `calc.go`, `calc_test.go`
- `repository/user_repository.go`
- `repository/mock_user_repository.go`
- `service/user_service.go`, `service/user_service_test.go`
- `service/exchange_service.go`, `service/exchange_service_test.go`
- `main.go` (tiny runnable demo)

## Run tests

```bash
go test -v
go test -v ./service
go test -v ./...
```

## Run demo

```bash
go run .
```

