# Endpoint: `ItemInfo` (boardno=14)

지역별 품목별 도·소매 가격정보 (조회일자 기준과 과거 가격 비교 필드 포함).

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=ItemInfo`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_productclscode` (string): 구분( `01`: 소매, `02`: 도매, default: `02` )
- `p_regday` (string): 조회일자
- `p_itemcategorycode` (string): 부류코드
- `p_itemcode` (string): 품목코드
- `p_kindcode` (string): 품종코드
- `p_productrankcode` (string): 등급코드
- `p_countycode` (string): 시군구 코드
- `p_convert_kg_yn` (string): kg 단위 환산여부

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=ItemInfo&p_productclscode=01&p_countycode=1101&p_regday=2020-07-16&p_itemcategorycode=100&p_itemcode=111&p_kindcode=01&p_productrankcode=07&p_convert_kg_yn=Y&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `data` (string): 응답 메세지
- `item` (string): 조회목록
- `countyname` (string): 시군구
- `unit` (string): 단위
- `price` (string): 조회일자 가격
- `weekprice` (string): 일주일전 가격
- `monthprice` (string): 1개월전 가격
- `yearprice` (string): 1년전 가격

## Error codes

| code | message |
| ---: | --- |
| `0` | Success |
| `1` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

