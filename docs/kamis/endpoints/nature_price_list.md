# Endpoint: `NaturePriceList` (boardno=11)

친환경농산물 품목별 가격정보 (`'05~'20.3.` 구간 문서 표기).

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=NaturePriceList`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_regday` (string): 조회일자
- `p_itemcategorycode` (string): 부류코드
- `p_itemcode` (string): 품목코드
- `p_kindcode` (string): 품종코드
- `p_productrankcode` (string): 등급코드
- `p_countrycode` (string): 시군구코드
- `p_convert_kg_yn` (string): kg 단위 환산여부

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=NaturePriceList&p_regday=2019-11-28&p_itemcategorycode=100&p_itemcode=111&p_kindcode=01&p_productrankcode=07&p_countrycode=1101&p_convert_kg_yn=Y&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields (as documented)

- `condition` (string): 요청 메세지
- `price` (string): 응답 메세지
- `item` (string): 조회목록
- `seqnum` (string): 일련번호
- `countyname` (string): 시군구
- `countyname1` (string): 시군구
- `marketname` (string): 마켓명
- `unit` (string): 단위
- `regday` (string): 일자 `yyyy-mm-dd hh:MM:SS`
- `price` (string): 가격
- `group_first_yn` / `group_last_yn` (string): 그룹 첫번째/마지막 여부
- `countyname_rowspan` (string): 시군구 셀 병합 갯수
- `countyname_first_yn` (string): 시군구 첫번째 여부
- `marketname_rowspan` / `marketname_first_yn` (string): 마켓 셀 병합 갯수/첫번째 여부

## Error codes

| code | message |
| ---: | --- |
| `000` | Success |
| `001` | no data |
| `200` | Wrong Parameters |
| `900` | Unauthenticated request |

