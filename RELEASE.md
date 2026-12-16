<!-- SPDX-License-Identifier: Apache-2.0 -->

# 릴리즈 빌드

GitHub Actions의 **ABLESTACK Release Build**는 Linux/macOS/Windows의
amd64/arm64 바이너리, 소스 압축 파일, Rocky Linux 9.9용 RPM과
`SHA256SUMS`를 생성합니다. CLI의 버전과 빌드 commit/date도 함께 주입합니다.

## 실행 방법

릴리즈 태그는 `vMAJOR.MINOR.PATCH` 또는 `MAJOR.MINOR.PATCH` 형식을
사용합니다. 예: `v6.6.1`. 이 workflow가 포함된 Upstream `main`의 커밋에
새 태그를 push하면 빌드 후 **초안 GitHub Release**가 생성됩니다.
태그는 자동으로 만들지 않으며 기존 공개 Release는 수정하지 않습니다.

수동 실행은 Actions → ABLESTACK Release Build → Run workflow에서
`tag`에 기존 태그를 입력합니다. 태그의 커밋은 해당 저장소 `main`에 포함되어야
합니다. `create_release=false`이면 Actions artifact만 제공하고,
`true`이면 Upstream에서 초안 Release를 생성하거나 같은 태그의 초안에
산출물을 갱신합니다. 공개 배포는 초안의 산출물을 검토한 후 Publish release로
진행합니다. 별도 PAT나 릴리즈 secret은 필요하지 않습니다.

PR/작업 브랜치/main의 패키징 관련 변경에서도 동일한 빌드를 수행합니다.
이때 버전은 `0.0.0`이며 `release-assets` artifact만 생성합니다.
태그 또는 Release를 만들지 않습니다.

## RPM

RPM은 고정된 공식 `rockylinux/rockylinux:9.9` 이미지에서 native 빌드하며
`/etc/os-release`가 Rocky 9.9인지 검사합니다. x86_64와 aarch64를 각각
해당 아키텍처의 runner에서 빌드합니다.

```text
ablestack-cloudmonkey-6.6.1-1.el9.x86_64.rpm
ablestack-cloudmonkey-6.6.1-1.el9.aarch64.rpm
```

패키지 이름은 `ablestack-cloudmonkey`, 실행 파일은 `/usr/bin/cmk`입니다.
RPM 안에는 라이선스와 사용 문서도 포함됩니다. 빌드 중 Go 테스트와 버전
검사를 수행하고, 별도로 RPM 설치·버전·파일 무결성·제거를 검증합니다.
패키지에 GPG 서명은 추가하지 않습니다.

Rocky Linux 9.9에서 설치하려면 다음과 같이 실행합니다.

```sh
sha256sum -c SHA256SUMS
sudo dnf install ./ablestack-cloudmonkey-6.6.1-1.el9.x86_64.rpm
cmk -v
```

## 로컬 빌드

커밋된 checkout에서 실행합니다. 바이너리 압축 파일에는 Go 1.20 이상,
git, tar, gzip, zip이 필요합니다. CI의 바이너리 빌드는 Go 1.27을 사용합니다.

```sh
scripts/build-release.sh 6.6.1 dist
```

RPM은 Rocky Linux 9.9에서 `git-core golang rpm-build tar gzip`을 설치한 뒤
다음 명령으로 빌드합니다. source archive는 현재 커밋에서 생성합니다.

```sh
scripts/build-rpm.sh 6.6.1 dist
```
