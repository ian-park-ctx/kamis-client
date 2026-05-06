# Endpoint: `periodWholesaleProductList` (boardno=16)

신)일별 품목별 도매 가격자료(기간 설정 가능, 최대 1년).

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=periodWholesaleProductList`

**HTTP method**: `GET`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_startday` (string): 조회기간 시작일
- `p_endday` (string): 조회기간 종료일
- `p_countrycode` (string): 지역코드
- `p_itemcategorycode` (string): 부류코드
- `p_itemcode` (string): 품목코드
- `p_kindcode` (string): 품종코드
- `p_productrankcode` (string): 등급코드
- `p_convert_kg_yn` (string): kg 단위 환산여부 (Y/N)

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=periodWholesaleProductList&p_startday=2024-08-01&p_endday=2024-08-09&p_itemcategorycode=100&p_itemcode=111&p_kindcode=01&p_productrankcode=04&p_countrycode=1101&p_convert_kg_yn=Y&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `data` (string): 응답 메세지
- `itemname` (string): 품목명
- `kindname` (string): 품종명
- `countyname` (string): 시군구
- `marketname` (string): 마켓명
- `yyyy` (string): 연도
- `regday` (string): 날짜
- `price` (string): 가격

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `001` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

