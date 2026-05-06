# Library usage (kamis-client)

## Instantiate the client

The client uses KAMIS Open-API query parameters:

- `p_cert_key` = `Config.CertKey`
- `p_cert_id` = `Config.CertID`
- `p_returntype` = `Config.ReturnType` (typically `json`)

Example:

```go
c, err := kamis.NewClient(kamis.Config{
  CertKey:    os.Getenv("KAMIS_CERT_KEY"),
  CertID:     os.Getenv("KAMIS_CERT_ID"),
  ReturnType: "json",
})
```

## Call an endpoint

Each client method maps 1:1 to a KAMIS `action` and has a corresponding normalized doc:

- `Client.DailyPriceByCategoryList` -> KAMIS `action=dailyPriceByCategoryList`
  - `docs/kamis/endpoints/daily_price_by_category_list.md`

If you add more methods, keep that documentation link pattern consistent so other projects and AI tooling can “know what the method does” by reading the normalized docs.