# Endpoint: `periodEcoPriceList` (boardno=12)

친환경농산물 가격정보 (`20.4~`).

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=periodEcoPriceList`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_startday` (string): 조회기간 시작일
- `p_endday` (string): 조회기간 종료일
- `p_itemcategorycode` (string): 부류코드
- `p_itemcode` (string): 품목코드
- `p_kindcode` (string): 품종코드
- `p_productrankcode` (string): 등급코드
- `p_countrycode` (string): 시군구코드
- `p_convert_kg_yn` (string): kg 단위 환산여부

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=periodEcoPriceList&p_strartday=2020-05-01&p_endday=2020-07-01&p_itemcategorycode=200&p_itemcode=212&p_kindcode=00&p_productrankcode=07&p_countrycode=1101&p_convert_kg_yn=Y&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `data` (string): 응답 메세지
- `item` (string): 조회목록
- `countyname` (string): 시군구
- `marketname` (string): 마켓명
- `unit` (string): 단위
- `regday` (string): 일자 `mm/dd`
- `price` (string): 가격

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `001` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

