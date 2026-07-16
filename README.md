## GO instalacao

go get -u github.com/gin-gonic/gin

## GORM


go get -u gorm.io/gorm

## 

go get -u gorm.io/driver/sqlite

## instala o postgre 

go get -u gorm.io/driver/postgres

## 
go get google.golang.org/grpc
go: downloading google.golang.org/genproto/googleapis/rpc v0.0.0-20260414002931-afd174a4e478
go: added google.golang.org/genproto/googleapis/rpc v0.0.0-20260414002931-afd174a4e478
go: added google.golang.org/grpc v1.82.0

go get google.golang.org/grpc 


go mod tidy

go: downloading github.com/google/go-cmp v0.7.0
go: downloading github.com/stretchr/testify v1.11.1
go: downloading gorm.io/driver/sqlite v1.6.0
go: downloading github.com/golang/protobuf v1.5.4
go: downloading go.opentelemetry.io/otel v1.43.0
go: downloading go.opentelemetry.io/otel/sdk/metric v1.43.0
go: downloading github.com/quic-go/go-ossfuzz-seeds v0.1.0
go: downloading go.uber.org/mock v0.6.0
go: downloading github.com/go-playground/assert/v2 v2.2.0
go: downloading github.com/davecgh/go-spew v1.1.1
go: downloading go.opentelemetry.io/otel/metric v1.43.0
go: downloading go.opentelemetry.io/otel/trace v1.43.0
go: downloading go.opentelemetry.io/otel/sdk v1.43.0
go: downloading github.com/pmezard/go-difflib v1.0.0
go: downloading gonum.org/v1/gonum v0.17.0
go: downloading gopkg.in/yaml.v3 v3.0.1
go: downloading github.com/cespare/xxhash/v2 v2.3.0
go: downloading github.com/go-logr/logr v1.4.3
go: downloading github.com/go-logr/stdr v1.2.2
go: downloading go.opentelemetry.io/auto/sdk v1.2.1
go: downloading github.com/google/uuid v1.6.0
go: downloading github.com/mattn/go-sqlite3 v1.14.22

go run main.go

## Texto ....
go mod tidy


omar@omar-IdeaPad-1-15IAU7:~/ecommerce-microservices/go-gateway$ curl http://localhost:8080/status
{"status":"Go Gateway operacional!"}