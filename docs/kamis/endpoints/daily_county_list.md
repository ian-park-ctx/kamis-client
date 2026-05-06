# Endpoint: `dailyCountyList` (boardno=10)

최근일자 지역별 도·소매 가격정보 (상품 기준).

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=dailyCountyList`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_countycode` (string): 지역코드

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=dailyCountyList&p_cert_key=111&p_cert_id=222&p_returntype=xml&p_countycode=1101`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `price` (string): 응답 메세지
- `county_code` (string): 지역코드
- `county_name` (string): 지역명
- `product_cls_code` (string): 구분(01:소매, 02:도매)
- `product_cls_name` (string): 구분 이름
- `category_code` (string): 부류코드
- `category_name` (string): 부류명
- `productno` (string): 품목코드
- `lastest_date` (string): 최근조사일
- `productName` (string): 품목명
- `item_name` (string): 품목명
- `unit` (string): 단위
- `day1` / `dpr1` (string): 최근 조사일자/가격
- `day2` / `dpr2` (string): 1일전 일자/가격
- `day3` / `dpr3` (string): 1개월전 일자/가격
- `day4` / `dpr4` (string): 1년전 일자/가격
- `direction` (string): 등락여부(0:가격하락 1:가격상승 2:등락없음)
- `value` (string): 등락율
- `result_code` (string): 결과코드

## Error codes

| code | message |
| ---: | --- |
| `0` | Success |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

