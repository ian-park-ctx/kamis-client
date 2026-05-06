# Endpoint: `recentlyPriceTrendList` (boardno=7)

최근 가격추이 조회(상품 기준) - 6번(`dailySalesList`) API와 연동해서 사용할 수 있다고 문서에 명시.

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=dailySalesList`

> 주의: KAMIS 문서 섹션 제목은 `recentlyPriceTrendList`로 표시되지만, 페이지의 “요청 URL” 항목에 `action=dailySalesList`로 표기되어 있습니다. 실제 구현 시 이 불일치를 확인해야 합니다.

## Authentication / common query parameters

- `p_cert_key` (string): 인증key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_regday` (string): 검색일자 `yyyy-mm-dd` (default: 최근가격조사일자)
- `p_productno` (string): 품목코드(필수)

## Sample URL (문서 표기)

`http://www.kamis.or.kr/service/price/xml.do?action=recentlyPriceTrendList&p_productno=212&p_regday=2015-10-01&p_cert_key=test&p_cert_id=test&p_returntype=xml`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `price` (string): 응답 메세지
- `yyyy` (string): 연도
- `d40` / `d30` / `d20` / `d10` / `d0` (string): 40/30/20/10/당일일자
- `mx` (string): 최고 가격
- `mn` (string): 최저 가격

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `001` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

