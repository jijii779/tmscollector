# Go 1.25.7 설치 명령어 (Linux, non-root)

본 문서는 Docker 없이 Linux 호스트에 Go v1.25.7을 사용자 로컬 경로로 설치하는 명령어를 정리한다.

## 1) Go 1.25.7 다운로드 및 설치

```bash
set -e
cd /tmp
curl -fL -o go1.25.7.linux-amd64.tar.gz https://go.dev/dl/go1.25.7.linux-amd64.tar.gz
rm -rf "$HOME/.local/go"
mkdir -p "$HOME/.local"
tar -C "$HOME/.local" -xzf go1.25.7.linux-amd64.tar.gz
"$HOME/.local/go/bin/go" version
```

정상 출력 예시:

```text
go version go1.25.7 linux/amd64
```

## 2) PATH 영구 설정 (~/.bashrc)

```bash
if grep -q 'export GOROOT=$HOME/.local/go' "$HOME/.bashrc"; then
  echo "GOROOT already configured"
else
  {
    echo ''
    echo '# Go 1.25.7 (user-local)'
    echo 'export GOROOT=$HOME/.local/go'
    echo 'export GOPATH=$HOME/go'
    echo 'export PATH=$GOROOT/bin:$GOPATH/bin:$PATH'
  } >> "$HOME/.bashrc"
  echo "Added Go env to ~/.bashrc"
fi
```

## 3) 현재 셸에 즉시 반영 및 검증

```bash
export GOROOT="$HOME/.local/go"
export GOPATH="$HOME/go"
export PATH="$GOROOT/bin:$GOPATH/bin:$PATH"
go version
```

또는 새 터미널에서:

```bash
source ~/.bashrc
go version
```

## 4) 제거(선택)

```bash
rm -rf "$HOME/.local/go"
# 필요하면 ~/.bashrc의 Go 관련 export 줄도 함께 제거
```
