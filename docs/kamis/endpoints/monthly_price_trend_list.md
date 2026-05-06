# Endpoint: `monthlyPriceTrendList` (boardno=8)

월평균 가격추이 조회(상품 기준) - 6번(`dailySalesList`) API와 연동해서 사용할 수 있다고 문서에 명시.

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=monthlyPriceTrendList`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `productno` (string): 품목코드(필수)
- `p_regday` (string): 검색일자 (default: 최근 가격조사일자)

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=monthlyPriceTrendList&p_productno=212&p_regday=2015-10-01&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `price` (string): 응답 메세지
- `yyyymm` (string): 연월
- `max` (string): 최고가격
- `min` (string): 최저가격

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `001` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

