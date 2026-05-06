# kamis-client (Go)

Go client library for the Korea Agricultural Marketing Information Service (KAMIS) Open-API.

This repo also includes normalized endpoint documentation under `docs/kamis/` so it is easy to see what each KAMIS `action` does.

## Project layout

- `kamis/`: Go client code
- `docs/kamis/`: normalized endpoint docs (from KAMIS `boardno=1..16`)
- `cmd/examples/`: runnable examples

## Quick start (library)

Set environment variables:

- `KAMIS_CERT_KEY`
- `KAMIS_CERT_ID`

Then call:

```go
import (
  "context"
  "log"
  "os"

  "kamis-client/kamis"
)

func main() {
  c, err := kamis.NewClient(kamis.Config{
    CertKey:    os.Getenv("KAMIS_CERT_KEY"),
    CertID:     os.Getenv("KAMIS_CERT_ID"),
    ReturnType: "json",
  })
  if err != nil { log.Fatal(err) }

  out, err := c.DailyPriceByCategoryList(context.Background(), kamis.DailyPriceByCategoryListRequest{
    ProductClsCode:   "02",
    ItemCategoryCode: "200",
    CountryCode:      "1101",
    Regday:           "2015-10-01",
    ConvertKgYN:      "N",
  })
  if err != nil { log.Fatal(err) }

  _ = out
}
```

## Tests

Unit tests use `httptest.Server` with mocked JSON responses (no real KAMIS key required):

```sh
go test ./...
```

