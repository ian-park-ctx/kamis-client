# Endpoint: `monthlySalesList` (boardno=3)

월별 도·소매 가격 정보 (축평원 데이터 제외).

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=monthlySalesList`

**HTTP method**: `GET`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_yyyy` (string): 연도
- `p_period` (string): 기간 설정 (default: `3년`)
- `p_itemcategorycode` (string): 부류코드
- `p_kindcode` (string): 품종코드
- `p_graderank` (string): 등급 (`상품`, `중품`)
- `p_countycode` (string): 시군구코드
- `p_itemcode` (string): 품목코드
- `p_convert_kg_yn` (string): Kg 단위 환산여부

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=monthlySalesList&p_yyyy=2015&p_period=3&p_itemcategorycode=100&p_itemcode=111&p_kindcode=01&p_graderank=2&p_countycode=1101&p_convert_kg_yn=N&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields

- `condition` (string): 요청 메세지
- `price` (string): 응답 메세지
- `productclscode` (string): 조사구분 (`01`: 소매, `02`: 도매)
- `m1..m12` (string): 1월~12월 값
- `yyyy` (string): 구분(연도)
- `item` (string): 조회 결과 list
- `yearavg` (string): 연평균
- `caption` (string): caption 정보

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

