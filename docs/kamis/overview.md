# KAMIS Open-API Client Documentation (Normalized)

This directory contains a normalized, AI-friendly view of KAMIS Open-API endpoints.

Source pages: `https://www.kamis.or.kr/customer/reference/openapi_list.do?action=detail&boardno={1..16}`

## Base URL

Most endpoints are invoked via:

`http://www.kamis.or.kr/service/price/xml.do`

Some sample URLs in KAMIS docs may reference `http://www.kamis.co.kr/...`; the action/query shape is the same.

## Authentication and common parameters

KAMIS uses the following query parameters:

- `p_cert_key` (string): 인증Key (API key)
- `p_cert_id` (string): 요청자id (API client id)
- `p_returntype` (string): response format
  - `json`: Json data
  - `xml`: XML data

Most endpoints also include:

- `action` (string): selects the endpoint behavior (e.g. `dailyPriceByCategoryList`)

## Error codes (common)

Many endpoints document these codes:

- `000`: Success.
- `001`: no data
- `200`: Wrong Parameters.
- `900`: Unauthenticated request.

Note: Some endpoints document minor variations (for example `0` vs `000`, or missing certain codes in the table). A robust client should treat these codes as semantically equivalent.

## Data availability / limits

KAMIS documents at least these limits:

- `periodProductList` (and related “period” endpoints) returns data only for about the last 1 year (as indicated on the page for boardno=2).
- `periodWholesaleProductList` indicates a maximum window of 1 year (boardno=16).

## Endpoint index (boardno -> action)


| boardno | action                       |
| ------- | ---------------------------- |
| 1       | `dailyPriceByCategoryList`   |
| 2       | `periodProductList`          |
| 3       | `monthlySalesList`           |
| 4       | `yearlySalesList`            |
| 5       | `periodNaturePriceList`      |
| 6       | `dailySalesList`             |
| 7       | `recentlyPriceTrendList`     |
| 8       | `monthlyPriceTrendList`      |
| 9       | `yearlyPriceTrendList`       |
| 10      | `dailyCountyList`            |
| 11      | `NaturePriceList`            |
| 12      | `periodEcoPriceList`         |
| 13      | `EcoPriceList`               |
| 14      | `ItemInfo`                   |
| 15      | `productInfo`                |
| 16      | `periodWholesaleProductList` |
