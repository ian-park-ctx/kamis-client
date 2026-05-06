# Endpoint: `periodProductList` (boardno=2)

일별 품목별 도·소매 가격 정보 (조회기간 설정).

> 안내: 이 API는 당일로부터 최근 1년간의 데이터만 제공한다고 명시되어 있습니다.

## Request

**Request URL**

`http://www.kamis.or.kr/service/price/xml.do?action=periodProductList`

**HTTP method**: `GET`

## Authentication / common query parameters

- `p_cert_key` (string): 인증Key
- `p_cert_id` (string): 요청자id
- `p_returntype` (string): `json` or `xml`

## Request parameters

- `p_startday` (string): 조회기간 시작일 (`YYYY-MM-DD`)
- `p_endday` (string): 조회기간 종료일 (`YYYY-MM-DD`)
- `p_productclscode` (string)
  - 구분: `01` (소매), `02` (도매), default `02`
- `p_itemcategorycode` (string): 부류코드
- `p_itemcode` (string): 품목코드
- `p_kindcode` (string): 품종코드
- `p_productrankcode` (string): 등급코드
- `p_countrycode` (string): 지역코드
  - 소매/도매 선택가능 지역 코드 목록이 문서에 나열됨
  - default: 전체지역
- `p_convert_kg_yn` (string)
  - `Y`: 1kg 단위 표시
  - `N`: 정보조사 단위 표시
  - default: `N`

## Sample URL

`http://www.kamis.or.kr/service/price/xml.do?action=periodProductList&p_productclscode=02&p_startday=2022-10-01&p_endday=2022-12-01&p_itemcategorycode=200&p_itemcode=212&p_kindcode=00&p_productrankcode=04&p_countrycode=1101&p_convert_kg_yn=Y&p_cert_key=111&p_cert_id=222&p_returntype=xml`

## Response fields

- `condition` (string): 요청 메세지
- `data` (string): 응답 메세지/결과 메세지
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

