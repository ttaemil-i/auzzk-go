```text
          _    _ _____________  __
     /\  | |  | |___  /___  / |/ /
    /  \ | |  | |  / /   / /| ' / 
   / /\ \| |  | | / /   / / |  <  
  / ____ \ |__| |/ /__ / /__| . \ 
 /_/    \_\____//_____/_____|_|\_\
                                  
```

# 오직(AUZZK)

치지직(CHZZK) 방송의 오디오 전용 HLS 주소를 자동으로 추출하고, 실시간으로 변경되는 HLS URL을 받아볼 수 있는 **비공식** Go 패키지입니다.

**경고!** 단순한 오디오 스트림 수신용으로 설계되었으며, 영상 재생/채팅 송신/인증 등의 고급 기능은 포함하지 않습니다.

<br>

This is an unofficial Go package for automatically extracting audio-only HLS stream URLs from CHZZK live streams.

And it periodically checks for updated HLS URLs and notifies your application via callbacks.

**Warning!** This package is only for HLS URL extraction (audio-only) and does not include playback logic.

## 특징(FEATURES)

- 실시간 HLS 오디오 스트림 URL 추출
- 방송 중 HLS 주소 변경 감지 및 자동 콜백
- 단일 함수로 빠른 연결 및 라이브 정보 로딩
- 최소 의존성(net/http, cookiejar only)
- 비동기 고루틴 기반 폴링 시스템

<br>

- Automatic extraction of audio-only HLS stream URLs
- Detects HLS URL changes during live broadcasts
- Simple Connect() interface
- Minimal dependencies (standard library only)
- Asynchronous polling loop to keep HLS fresh

## 지원 환경(ENVIRONMENT SUPPORT)

Go 1.21 이상

<br>

Go 1.21 or higher

## 설치(INSTALLATION)
```bash
go get github.com/ttaemil-i/auzzk-go/auzzk
```

## 빠른 시작(QUICK START)
```go
package main

import (
	"fmt"
	"time"

	"github.com/auzzk/auzzk-go/auzzk"
)

func main() {
	// https://chzzk.naver.com/live/{CHANNEL_ID}
	client, err := auzzk.Connect("CHANNEL_ID")
	if err != nil {
		fmt.Println("Connect error:", err)
		return
	}

	client.OnHLS(func(h string) {
		fmt.Println("[HLS] Audio-only URL:", h)
	})

	client.Start()
	//client.Disconnect()
}

```

## 의존성(DEPENDENCIES)

Go 표준 라이브러리만 사용

<br>

Use only the Go standard library

- net/http
- net/http/cookiejar
- encoding/json

## 라이선스(LICENSE)
MIT License
Copyright (c) 2025 ttaemil-i