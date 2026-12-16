<!-- SPDX-License-Identifier: Apache-2.0 -->

# Mold Europa 호환성 및 검증

## 분석 및 적용 방향

Apache 원본의 키 인증은 `auto`에서 HMAC-SHA512를 탐색하고 실패하면
HMAC-SHA1을 시도합니다. Mold SDK의 HMAC-SHA256 계약을 지원하지 않아
Europa 키 인증에 사용할 수 없습니다. 또한 Go의 기본 URL 인코딩은 `~`를
그대로 두어 Java URLEncoder를 사용하는 Mold의 서명과 달라집니다.

이 포크는 키 인증을 HMAC-SHA256으로 고정합니다. 인증 알고리즘 탐색용
`listApis` 요청과 SHA1/SHA512 fallback을 제거하며, 사용자가 요청한 API를
한 번 실행합니다. 인증 실패 시 비밀번호 로그인이나 다른 서명으로 재시도하지
않습니다. API 자동 완성용 명시적 `sync` 기능은 계속 사용할 수 있습니다.

서명은 키 정렬 → 값 인코딩 → canonical 문자열 전체 소문자 변환 →
HMAC-SHA256 → Base64 순서입니다. 공백은 `%20`, 별표는 `*`, 물결표는
`%7E`로 인코딩하며, `signatureversion=3`과 15분 후의 `expires`를 포함합니다.
서명은 GET 쿼리 또는 POST form으로 전달합니다.

ID/PASSWORD의 `login` 및 sessionkey 인증 경로는 유지합니다. 완전한
API key/secret key 쌍이 있으면 키 인증이 우선합니다.

## 프로필 이관

새 프로필의 `signaturealgorithm` 기본값은 `HmacSHA256`입니다. 기존 설정의
누락 값, `auto`, `HmacSHA1`, `HmacSHA512`는 읽기/저장 시 `HmacSHA256`으로
이관합니다. 키와 비밀번호 값은 변경하지 않습니다. `auto` 입력은 SHA256의
호환 별칭이며 서버 탐색을 수행하지 않습니다. 새 설정으로 SHA1/SHA512를
선택할 수 없습니다. Apache의 SHA1/SHA512 전용 서버에 연결하던 프로필도
이관되므로, 해당 서버와의 키 인증 호환성은 제공하지 않습니다.

명시적으로 설정하려면 다음 명령을 사용합니다.

```text
cmk set signaturealgorithm HmacSHA256
```

## 자동 검증

`cmd/testdata/mold-signing.json`은
[Mold SDK의 고정 계약 벡터](https://github.com/ablecloud-team/ablestack-mold-go/blob/main/cloudstack/testdata/mold-signing.json)와
동일한 공개 테스트 값입니다. 비밀키는 테스트 전용 가짜 값입니다.
고정 canonical 문자열과 서명을 검증하고, 독립적인 서버 측 인코더를 사용하는
HTTP 테스트로 GET/POST, 특수문자·한글, 만료 정보, 인증 실패 시 무재시도,
ID/PASSWORD 세션 인증을 검증합니다. 프로필 이관은 활성/비활성 프로필을
모두 검사합니다.

```sh
make vendor-check
go vet -mod=vendor ./...
go test -mod=vendor -race -count=1 ./...
go build -mod=vendor -o bin/cmk .
```

원본 Actions 6개(Build, PR 바이너리 빌드, Simulator CI, PR 빌드 댓글,
Lint, RAT)를 모두 제거하고 `.github/workflows/ablestack-cloudmonkey.yml`로
교체합니다. 새 CI는 Go 1.20/1.27에서 formatting, vendor patch, vet,
race 테스트, 빌드를 수행하고 Linux/macOS/Windows의 amd64/arm64를
교차 빌드합니다. Push/PR 및 수동 실행을 지원하며, 실서버 인증정보를 요구하지
않습니다. 실제 Europa 환경의 API 전체 기능 검증은 별도로 수행해야 합니다.

## Europa 실서버 확인

2026-12-16에 `4.23.0.0-Mold.Europa-202612152043` 서버를 대상으로
빌드한 CLI에서 다음 조회 전용 검증을 수행했습니다.

| 항목 | 결과 |
| --- | --- |
| SHA256 키 인증 GET/POST `listZones` | 성공, 각각 zone 1개 조회 |
| SHA256 키 인증 GET/POST `listCapabilities` | 성공, Europa 버전 확인 |
| SHA1 저장 프로필의 SHA256 이관 | 성공, GET/POST 조회 확인 |
| ID/PASSWORD 로그인 후 GET/POST `listZones` | 성공 |
| 잘못된 secret key의 `listZones` | 인증 거부 확인 |
| 공백·`+`·`%`·`*`·`~`·한글을 포함한 조회 필터 | GET 성공 |

서버의 내부 인증서 체인을 로컬에서 신뢰하지 않아, 실서버 시험에는 임시
프로필의 `verifycert=false`를 사용했습니다. TLS 신뢰 체인 검증 성공을
의미하지 않습니다. 제품 기본값은 `verifycert=true`이며 운영 연결에는
서버 CA를 신뢰하도록 설정해야 합니다. VM 생성·삭제 등 자원 변경 API는
실서버에서 실행하지 않았습니다.
