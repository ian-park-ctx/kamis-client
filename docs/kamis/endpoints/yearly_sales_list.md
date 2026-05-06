# Endpoint: `yearlySalesList` (boardno=4)

연도별 도·소매 가격 정보 (축평원 데이터 제외).

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=yearlySalesList`

**HTTP method**: `GET`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_yyyy` (string): 연도
- `p_kindcode` (string): 품종코드
- `p_graderank` (string): 등급 (`상품`, `중품`)
- `p_countycode` (string): 시군구코드
- `p_itemcode` (string): 품목코드
- `p_itemcategorycode` (string): 부류코드
- `p_convert_kg_yn` (string): kg 단위 환산여부

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=yearlySalesList&p_yyyy=2015&p_itemcategorycode=100&p_itemcode=111&p_kindcode=01&p_graderank=1&p_countycode=1101&p_convert_kg_yn=N&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields

- `condition` (string): 요청 메세지
- `price` (string): 응답 메세지
- `item` (string): 결과리스트
- `div` (string): 구분(연도)
- `avg_data` (string): 평균
- `max_data` (string): 최대
- `min_data` (string): 최소
- `stddev_data` (string): 표준편차
- `cv_data` (string): 변동계수
- `af_data` (string): 진폭계수

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

