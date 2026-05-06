# Endpoint: `dailyPriceByCategoryList` (boardno=1)

Daily 부류별 도·소매 가격 정보.

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=dailyPriceByCategoryList`

**HTTP method**: `GET` (query parameters)

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_product_cls_code` (string)
  - 구분: `01` (소매), `02` (도매), default `02`
- `p_item_category_code` (string)
  - 부류코드:
    - `100` 식량작물
    - `200` 채소류
    - `300` 특용작물
    - `400` 과일류
    - `500` 축산물
    - `600` 수산물
  - default `100`
- `p_country_code` (string)
  - 지역코드(소매/도매 선택가능 지역 목록)
  - default: 전체지역
- `p_regday` (string): 날짜 `yyyy-mm-dd`
  - default: 최근 조사일자
- `p_convert_kg_yn` (string)
  - `Y`: 1kg 단위 표시
  - `N`: 정보조사 단위 표시
  - default: `N`

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=dailyPriceByCategoryList&p_product_cls_code=02&p_country_code=1101&p_regday=2015-10-01&p_convert_kg_yn=N&p_item_category_code=200&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields

The response documents these fields:

- `condition` (string): 요청 메세지
- `data` (string): 응답 메세지
- `item_name` (string): 품목명
- `itemcode` (string): 품목코드
- `kind_name` (string): 품종명
- `kindcode` (string): 품종코드
- `rank` (string): 상태(상품, 중품)
- `unit` (string): 단위
- `day1..day7` (string): 일자(조회일자 기준)
- `dpr1..dpr7` (string): 해당 일자의 가격

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `001` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

