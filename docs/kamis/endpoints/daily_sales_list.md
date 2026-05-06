# Endpoint: `dailySalesList` (boardno=6)

최근일자 도·소매 가격정보 (상품 기준) - 상품 기준 최근 조사/가격 비교.

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=dailySalesList`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=dailySalesList&p_cert_key=test&p_cert_id=test&p_returntype=xml`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `price` (string): 응답 메세지
- `product_cls_code` (string): 구분(01:소매, 02:도매)
- `product_cls_name` (string): 구분 이름
- `category_code` (string): 부류코드
- `category_name` (string): 부류명
- `productno` (string): 품목코드
- `lastest_date` (string): 최근조사일
- `productName` (string): 품목명
- `item_name` (string): 품목명
- `unit` (string): 단위
- `day1` (string): 최근 조사일자
- `dpr1` (string): 최근 조사일자 가격
- `day2` (string): 1일전 일자
- `dpr2` (string): 1일전 가격
- `day3` (string): 1개월전 일자
- `dpr3` (string): 1개월전 가격
- `day4` (string): 1년전 일자
- `dpr4` (string): 1년전 가격
- `direction` (string): 등락여부(0:하락, 1:상승, 2:등락없음)
- `value` (string): 등락율
- `result_code` (string): 결과코드

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

