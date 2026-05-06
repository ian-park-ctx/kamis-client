# Endpoint: `productInfo` (boardno=15)

농축수산물 품목 및 등급 코드표 / 품목 메타정보.

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=productInfo`

## Authentication / common query parameters

- `p_returntype` (string): `json` or `xml`

Some parameters in the doc include both:

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id

## Request parameters (as documented)

- `p_startday` (string): 조회기간 시작일
- `p_endday` (string): 조회기간 종료일
- `p_countrycode` (string): 지역코드
- `p_convert_kg_yn` (string): kg 단위 환산여부
- `p_itemcategorycode` (string): 부류코드
- `p_itemcode` (string): 품목코드
- `p_kindcode` (string): 품종코드
- `p_productrankcode` (string): 등급코드
- `p_cert_key` (string)
- `p_cert_id` (string)

## Response fields (as documented)

- `itemcategorycode` / `itemcategoryname`
- `itemcode` / `itemname`
- `kindcode` / `kindname`
- `wholesale_unit` / `wholesale_unitsize`
- `retail_unit` / `retail_unitsize`
- `eco_unit` / `eco_unitsize`
- `whole_productrankcode`
- `retail_productrankcode`
- `new_natreu_productrankcode` (문서 표기)
- `price` (string): 가격
- `marketname` (string)
- `yyyy` (string): 연도
- `regday` (string): 날짜
- `countyname` (string)
- `data` (string): 응답 메세지
- `condition` (string): 요청 메세지

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `001` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

