<!-- SPDX-License-Identifier: Apache-2.0 -->

# ABLESTACK CloudMonkey

[![CI](https://github.com/ablecloud-team/ablestack-cloudmonkey/actions/workflows/ablestack-cloudmonkey.yml/badge.svg?branch=main)](https://github.com/ablecloud-team/ablestack-cloudmonkey/actions/workflows/ablestack-cloudmonkey.yml)
[![Release Build](https://github.com/ablecloud-team/ablestack-cloudmonkey/actions/workflows/release.yml/badge.svg?branch=main)](https://github.com/ablecloud-team/ablestack-cloudmonkey/actions/workflows/release.yml)

ABLESTACK Mold Europa의 API를 호출하는 Go 기반 CLI입니다. 실행 파일 이름은
`cmk`이며, 대화형 셸과 단일 명령 실행을 지원합니다.
[Apache CloudStack CloudMonkey](https://github.com/apache/cloudstack-cloudmonkey)를
기반으로 Mold의 인증 방식과 릴리즈 환경에 맞게 개선한 프로젝트입니다.

- API Key / Secret Key 인증: **HMAC-SHA256**으로 요청 서명
- ID / PASSWORD 인증: 로그인 후 sessionkey 사용
- 기존 프로필의 서명 설정을 SHA256으로 자동 이관
- Linux·macOS·Windows의 amd64/arm64 바이너리 제공을 위한 릴리즈 빌드
- Rocky Linux 9.9 기반 x86_64/aarch64 RPM 빌드 및 설치 검증

## 문서 및 저장소

| 항목 | 링크 |
| --- | --- |
| 개발 Upstream | [ablecloud-team/ablestack-cloudmonkey](https://github.com/ablecloud-team/ablestack-cloudmonkey) |
| 인증 계약·프로필 이관·실서버 검증 | [MOLD_COMPATIBILITY.md](MOLD_COMPATIBILITY.md) |
| 릴리즈·RPM 설치·로컬 패키징 | [RELEASE.md](RELEASE.md) |
| 릴리즈 목록 | [GitHub Releases](https://github.com/ablecloud-team/ablestack-cloudmonkey/releases) |
| 원본 명령 사용법 참고 | [Apache CloudMonkey Wiki](https://github.com/apache/cloudstack-cloudmonkey/wiki) |

## 설치

정식 배포 파일은 [Releases](https://github.com/ablecloud-team/ablestack-cloudmonkey/releases)에서
확인합니다. 릴리즈 목록이 비어 있으면 소스에서 빌드하거나
[ABLESTACK Release Build](https://github.com/ablecloud-team/ablestack-cloudmonkey/actions/workflows/release.yml)의
실행 결과에서 `release-assets` artifact를 내려받을 수 있습니다.

PR·브랜치 검증에서 생성하는 **`0.0.0`은 시험용 버전**입니다. 정식 릴리즈는
버전 태그를 기준으로 빌드합니다.

| 환경 | 아키텍처 | 배포 형식 |
| --- | --- | --- |
| Linux | amd64, arm64 | `.tar.gz` |
| macOS | amd64, arm64 | `.tar.gz` |
| Windows | amd64, arm64 | `.zip` (`cmk.exe`) |
| Rocky Linux 9.9 | x86_64, aarch64 | `.rpm` (`/usr/bin/cmk`) |

바이너리 압축 파일은 OS와 아키텍처에 맞는 파일을 풀어 `cmk` 또는 `cmk.exe`를
실행 경로에 배치합니다. `amd64`는 `x86_64`, `arm64`는 `aarch64`에 해당합니다.
산출물에는 소스 압축 파일과 `SHA256SUMS`도 포함됩니다.

### Rocky Linux 9.9 RPM

다운로드한 RPM과 `SHA256SUMS`가 있는 디렉터리에서 실행합니다.

```sh
sha256sum --ignore-missing -c SHA256SUMS
sudo dnf install ./ablestack-cloudmonkey-*.x86_64.rpm
cmk -v
```

ARM64 환경에서는 `.aarch64.rpm`을 설치합니다. 패키지 이름은
`ablestack-cloudmonkey`이며, 명령은 `cmk`입니다.

### 소스 빌드

Go 1.20 이상과 Git이 필요합니다. 현재 CI는 Go 1.20/1.27을 검증하며,
릴리즈 바이너리 빌드에는 Go 1.27을 사용합니다.

```sh
git clone https://github.com/ablecloud-team/ablestack-cloudmonkey.git
cd ablestack-cloudmonkey
go build -mod=vendor -o bin/cmk .
./bin/cmk -v
```

필요하면 빌드한 파일을 실행 경로에 설치합니다.

```sh
sudo install -m 0755 bin/cmk /usr/local/bin/cmk
```

## Mold 연결

기본 설정 파일은 `~/.cmk/config`입니다. 아래 URL과 인증값은 예시이므로
접속할 Mold 서버의 값으로 바꿉니다. API URL은 `/client/api`까지 지정합니다.
TLS 인증서 검증은 기본으로 활성화되므로 내부 CA를 사용하는 환경에서는
클라이언트 운영체제가 해당 CA를 신뢰하도록 준비합니다.

### API Key / Secret Key

```sh
cmk set profile europa
cmk set url https://mold.example.com:18443/client/api
cmk set apikey 'YOUR_API_KEY'
cmk set secretkey 'YOUR_SECRET_KEY'
cmk sync
cmk listZones
```

키 요청은 HMAC-SHA256으로 서명합니다. `signaturealgorithm`의 기본값은
`HmacSHA256`이며, 별도로 지정하지 않아도 적용됩니다.

기존 설정의 누락 값, `auto`, `HmacSHA1`, `HmacSHA512`는 로드·저장 시
`HmacSHA256`으로 이관됩니다. `auto`도 SHA256을 사용하며 SHA1/SHA512를
탐색하거나 fallback하지 않습니다. SHA1/SHA512 전용 Apache 서버와의
키 인증 호환성은 제공하지 않습니다.

### ID / PASSWORD

키를 설정하지 않은 별도 프로필에서 로그인 인증을 사용할 수 있습니다.

```sh
cmk set profile europa-password
cmk set url https://mold.example.com:18443/client/api
cmk set username 'YOUR_ID'
cmk set password 'YOUR_PASSWORD'
cmk set domain /
cmk sync
cmk listZones
```

API Key와 Secret Key가 모두 설정되어 있으면 키 인증이 우선합니다.
키 인증에 실패했을 때 비밀번호 로그인으로 전환하지 않습니다.

### 명령 실행

`sync`는 해당 계정에서 사용할 수 있는 API를 조회하고 자동 완성 캐시를
갱신합니다. 인증과 권한이 준비된 뒤 실행합니다.

```sh
cmk -p europa listZones
cmk -p europa listCapabilities
cmk -p europa
```

마지막 명령은 대화형 셸을 시작합니다. `-p`로 선택할 프로필은 미리 생성하고
URL과 인증값을 저장해 둡니다. API 지원 여부와 호출 권한은 Mold 서버 및
접속 계정에 따라 결정됩니다.

## 환경변수와 실행 옵션

같은 옵션에서는 명시적 CLI 플래그가 환경변수보다 우선합니다.

| 환경변수 | 플래그 | 용도 |
| --- | --- | --- |
| `CMK_CONFIG` | `-c` | 기존 설정 파일 경로 |
| `CMK_PROFILE` | `-p` | 기존 서버 프로필 선택 |
| `CMK_URL` | `-u` | API URL |
| `CMK_API_KEY` | `-k` | API Key |
| `CMK_SECRET_KEY` | `-s` | Secret Key |
| `CMK_OUTPUT` | `-o` | 출력 형식 |
| `CMK_DEBUG` | `-d` | 디버그 모드 (`true` 또는 `1`) |

`CMK_CONFIG`로 지정하는 파일과 `CMK_PROFILE`로 선택하는 프로필은 이미
존재해야 합니다. `-p` 또는 `CMK_PROFILE`을 함께 지정하면 URL과 키는
`-u`/`-k`/`-s` 및 관련 환경변수 대신 선택한 프로필의 저장값이 적용됩니다.
접속 URL과 인증값은 해당 프로필에 먼저 설정합니다.

## 개발 및 검증

의존성은 `vendor/`를 사용하며 로컬 readline 패치를 포함합니다.
race 테스트에는 CGO 활성화와 C 컴파일러가 필요합니다.
CI와 동일한 기본 검증은 다음과 같습니다.

```sh
make vendor-check
go vet -mod=vendor ./...
go test -mod=vendor -race -count=1 ./...
go build -mod=vendor -o bin/cmk .
```

[ABLESTACK CloudMonkey CI](https://github.com/ablecloud-team/ablestack-cloudmonkey/actions/workflows/ablestack-cloudmonkey.yml)는
Go 1.20/1.27의 formatting·vendor patch·vet·race 테스트와
Linux/macOS/Windows amd64/arm64 교차 빌드를 수행합니다. 서명 고정 벡터,
GET/POST 요청, 프로필 이관, 키 인증 실패, ID/PASSWORD 세션 인증도 검증합니다.

## 릴리즈

[ABLESTACK Release Build](https://github.com/ablecloud-team/ablestack-cloudmonkey/actions/workflows/release.yml)는
바이너리 6종, 소스, RPM 2종과 SHA256 체크섬을 생성합니다.
RPM은 고정된 Rocky Linux 9.9 이미지에서 각 아키텍처로 빌드하고,
설치·버전·파일 무결성·제거까지 검사합니다.

- Upstream `main`에 포함된 커밋의 `vMAJOR.MINOR.PATCH` 또는
  `MAJOR.MINOR.PATCH` 태그를 push하면 빌드 후 초안 GitHub Release를 생성합니다.
- 수동 실행은 기존 태그를 지정합니다. `create_release=false`는 artifact만
  제공하고, `true`는 Upstream의 초안 Release에 산출물을 첨부합니다.
- 패키징 관련 PR·브랜치 변경은 `0.0.0`으로 검증하며 artifact를 제공합니다.

실행 절차, 파일 이름, 로컬 패키징 방법은 [RELEASE.md](RELEASE.md)를 참고합니다.

## 기여 및 라이선스

변경은 작업 브랜치에서 작성하고 검증한 뒤
[Upstream Pull Request](https://github.com/ablecloud-team/ablestack-cloudmonkey/pulls)로
제안합니다. Mold 인증 및 배포 동작은 이 저장소의 문서를 기준으로 확인합니다.

이 프로젝트는 Apache CloudStack CloudMonkey에서 파생되었으며,
[Apache License 2.0](LICENSE)을 따릅니다.
