# SPDX-License-Identifier: Apache-2.0
%global debug_package %{nil}

Name:           ablestack-cloudmonkey
Version:        %{cmk_version}
Release:        1%{?dist}
Summary:        Command line client for ABLESTACK Mold Europa
License:        Apache-2.0
URL:            https://github.com/ablecloud-team/ablestack-cloudmonkey
Source0:        %{name}-%{version}.tar.gz
BuildRequires:  golang >= 1.20
Provides:       cmk = %{version}-%{release}

%description
ABLESTACK CloudMonkey is an interactive shell and command line client for
Mold Europa. API key authentication uses HMAC-SHA256.

%prep
%setup -q

%build
CGO_ENABLED=0 go build -mod=vendor -trimpath -buildvcs=false \
    -ldflags '-s -w -X github.com/apache/cloudstack-cloudmonkey/config.BuildVersion=%{version} -X main.GitSHA=%{cmk_git_sha} -X main.BuildDate=%{cmk_build_date}' \
    -o cmk .

%install
install -Dpm 0755 cmk %{buildroot}%{_bindir}/cmk

%check
go test -mod=vendor ./...
./cmk -v | grep -F ' %{version} (build: %{cmk_git_sha},'

%files
%license LICENSE
%doc README.md MOLD_COMPATIBILITY.md RELEASE.md
%{_bindir}/cmk
